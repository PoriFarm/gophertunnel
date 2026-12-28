package minecraft

import (
	"testing"
	"time"
)

// packDownloader is a player in a simulated download: ping is how long the game takes to ask for its next chunk.
type packDownloader struct {
	joins, ping time.Duration
	chunks      int // to get; it leaves after them

	asks, sent time.Time
	first      time.Time
	got        int
	done       time.Time
}

// simulatePacks lets the players download without waiting for real time, the way Conn sends chunks: the pause
// since the last chunk first, then the limiter. It returns the most bytes sent in any second after the first one.
func simulatePacks(l *ResourcePackLimiter, pause time.Duration, players []*packDownloader) (most float64) {
	start := time.Unix(1000, 0)
	for _, p := range players {
		p.asks = start.Add(p.joins)
	}
	perSecond := map[int]int{}
	for {
		var p *packDownloader
		for _, q := range players {
			if q.got < q.chunks && (p == nil || q.asks.Before(p.asks)) {
				p = q
			}
		}
		if p == nil {
			break
		}
		at := p.asks
		if l != nil {
			at = at.Add(l.turn(at, p.sent, DefaultResourcePackChunkSize))
		}
		if p.got++; p.got == 1 {
			p.first = at
		}
		p.sent, p.done = at, at
		p.asks = at.Add(max(p.ping, pause))
		perSecond[int(at.Sub(start)/time.Second)] += DefaultResourcePackChunkSize
	}
	for s, n := range perSecond {
		if s > 0 {
			most = max(most, float64(n))
		}
	}
	return most
}

func packCrowd(n, chunks int, ping func(int) time.Duration) (l []*packDownloader) {
	for i := range n {
		l = append(l, &packDownloader{joins: time.Duration(i) * 7 * time.Millisecond, ping: ping(i), chunks: chunks})
	}
	return l
}

// TestResourcePackLimiterNeverSlower downloads 89 MB with crowds of all sizes and mixed pings: nobody is slower
// than at the default pace without a limiter, and all of them together stay under the limit or that pace.
func TestResourcePackLimiterNeverSlower(t *testing.T) {
	const limit, chunks = 12e6, 680
	pace := DefaultResourcePackChunkSize / DefaultResourcePackChunkSendDelay.Seconds()
	ping := func(i int) time.Duration {
		return []time.Duration{2, 20, 60, 150, 190, 350}[i%6] * time.Millisecond
	}
	for _, pause := range []time.Duration{0, 50 * time.Millisecond, 200 * time.Millisecond} {
		for _, n := range []int{1, 2, 5, 10, 18, 19, 30, 60, 100} {
			before, after := packCrowd(n, chunks, ping), packCrowd(n, chunks, ping)
			simulatePacks(nil, DefaultResourcePackChunkSendDelay, before)
			most := simulatePacks(NewResourcePackLimiter(limit), pause, after)
			for i := range after {
				if was, is := before[i].done, after[i].done; is.After(was) {
					t.Errorf("pause %v, %d players: player %d (ping %v) takes %v longer than at the default pace", pause, n, i, after[i].ping, is.Sub(was))
				}
			}
			if allowed := max(limit, float64(n)*pace); most > allowed*1.1 {
				t.Errorf("pause %v, %d players: %.1f MB in one second, want at most %.1f", pause, n, most/1e6, allowed/1e6)
			}
		}
	}
}

// TestResourcePackLimiterShares checks that those who came first do not keep the others waiting, and that the ones
// who stay are fast again when a crowd is done.
func TestResourcePackLimiterShares(t *testing.T) {
	const limit, pause = 12e6, 50 * time.Millisecond
	ping := func(int) time.Duration { return 20 * time.Millisecond }
	speed := func(p *packDownloader) float64 {
		return float64(p.got-1) * DefaultResourcePackChunkSize / p.done.Sub(p.first).Seconds()
	}
	// Ten players share the 12 MB: 1.2 MB each, whoever was first.
	ten := packCrowd(10, 400, ping)
	simulatePacks(NewResourcePackLimiter(limit), pause, ten)
	for i, p := range ten {
		if s := speed(p); s < 1.1e6 || s > 1.35e6 {
			t.Errorf("player %d of ten gets %.2f MB a second, want about 1.2", i, s/1e6)
		}
	}
	// Three are downloading when seven more come: the late ones are not behind them.
	late := packCrowd(10, 400, ping)
	for _, p := range late[3:] {
		p.joins += 10 * time.Second
	}
	simulatePacks(NewResourcePackLimiter(limit), pause, late)
	for i, p := range late[3:] {
		if s := speed(p); s < 1.1e6 {
			t.Errorf("late player %d gets %.2f MB a second, want at least 1.1", i, s/1e6)
		}
	}
	// Of a hundred only one stays. After a second it gets what one player alone gets.
	stays := packCrowd(100, 20, ping)
	stays[0].chunks = 400
	simulatePacks(NewResourcePackLimiter(limit), pause, stays)
	crowd := time.Duration(0)
	for _, p := range stays[1:] {
		crowd = max(crowd, p.done.Sub(stays[0].first))
	}
	alone := time.Duration(400) * pause
	if took := stays[0].done.Sub(stays[0].first); took > crowd+alone+time.Second {
		t.Errorf("the one who stays takes %v, the crowd %v and a player alone %v", took, crowd, alone)
	}
}
