package minecraft

import (
	"context"
	"sync"
	"time"

	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
)

const (
	// DefaultResourcePackChunkSize is the size of a single chunk of data from a resource pack sent by a
	// Listener: 128 KiB.
	DefaultResourcePackChunkSize = 1024 * 128
	// DefaultResourcePackChunkSendDelay is the delay a Listener leaves between ResourcePackChunkData
	// packets, so slow clients are not flooded while downloading packs. Clients after 1.26.30 may fail
	// resource pack downloads when pack chunks are sent too aggressively.
	DefaultResourcePackChunkSendDelay = 200 * time.Millisecond
)

// ResourcePackDeliveryConfig controls how a Listener sends resource pack data to clients. The zero value
// keeps the conservative defaults.
type ResourcePackDeliveryConfig struct {
	// ChunkSize is the size of each ResourcePackChunkData payload. Zero uses DefaultResourcePackChunkSize.
	ChunkSize uint32
	// ChunkSendDelay is the delay after each ResourcePackChunkData packet. Zero uses
	// DefaultResourcePackChunkSendDelay; a negative delay disables pacing.
	ChunkSendDelay time.Duration
	// Limiter caps the pack data sent to all connections together, down to the default pace for each. Listeners
	// of one server share one Limiter. Nil sends without a cap.
	Limiter *ResourcePackLimiter
	// OnFinish, if set, is called once for every connection that asked for packs: when the client said it has
	// them all, or when the connection ended before that.
	OnFinish func(ResourcePackDownload)
}

// ResourcePackDownload describes how one connection received its resource packs.
type ResourcePackDownload struct {
	// Identity is the player who downloaded the packs.
	Identity login.IdentityData
	// Completed is false if the connection ended before the client had all packs.
	Completed bool
	// Packs is how many packs the client asked for, Chunks and Bytes what was sent of them.
	Packs, Chunks int
	Bytes         uint64
	// Took is the time from the request for the packs until the end.
	Took time.Duration
	// Asking is the time spent waiting for the client to ask for its next chunk after one was sent. It is close
	// to zero if the client asks for chunks ahead of receiving them.
	Asking time.Duration
}

// ResourcePackLimiter shares out the speed above the default pace, so that players downloading packs together
// cannot take all the bandwidth that players in the game need. Connections wait for their turn in the order they
// ask, one chunk each, which shares the bandwidth evenly. No connection waits longer than
// DefaultResourcePackChunkSendDelay after its last chunk: a crowd is never slower than without a limiter at the
// default pace. The data sent stays under the limit, or under that pace for everyone if that is more.
type ResourcePackLimiter struct {
	bytesPerSecond float64
	mu             sync.Mutex
	next           time.Time
}

// NewResourcePackLimiter returns a limiter for the bytes per second passed, or nil (no cap) if it is not positive.
func NewResourcePackLimiter(bytesPerSecond float64) *ResourcePackLimiter {
	if bytesPerSecond <= 0 {
		return nil
	}
	return &ResourcePackLimiter{bytesPerSecond: bytesPerSecond}
}

// wait blocks until n bytes may be sent to a connection that got its last chunk at the time passed.
func (l *ResourcePackLimiter) wait(ctx context.Context, sent time.Time, n int) error {
	if l == nil {
		return nil
	}
	return waitResourcePackChunkSendDelay(ctx, l.turn(time.Now(), sent, n))
}

// turn takes the next turn for n bytes and returns how long it is until then. sent is when the connection got its
// last chunk, zero if it has none yet.
func (l *ResourcePackLimiter) turn(now, sent time.Time, n int) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.next.Before(now) {
		l.next = now
	}
	wait := min(l.next.Sub(now), max(sent.Add(DefaultResourcePackChunkSendDelay).Sub(now), 0))
	l.next = l.next.Add(time.Duration(float64(n) / l.bytesPerSecond * float64(time.Second)))
	// Nobody waits longer than this, so turns further away would only slow down those who stay when a crowd is done.
	if last := now.Add(DefaultResourcePackChunkSendDelay); l.next.After(last) {
		l.next = last
	}
	return wait
}

// resourcePackProgress is the state of sending packs to one connection. Only its receiving goroutine uses it.
type resourcePackProgress struct {
	started, sent time.Time
	download      ResourcePackDownload
}

// finish reports the download once.
func (p *resourcePackProgress) finish(config ResourcePackDeliveryConfig, completed bool) {
	if p.started.IsZero() {
		return
	}
	p.download.Completed, p.download.Took = completed, time.Since(p.started)
	p.started = time.Time{}
	if config.OnFinish != nil {
		config.OnFinish(p.download)
	}
}

// defaultResourcePackDeliveryConfig returns the default resource pack delivery configuration.
func defaultResourcePackDeliveryConfig() ResourcePackDeliveryConfig {
	return ResourcePackDeliveryConfig{
		ChunkSize:      DefaultResourcePackChunkSize,
		ChunkSendDelay: DefaultResourcePackChunkSendDelay,
	}
}

// normalized returns the configuration with defaults filled in.
func (config ResourcePackDeliveryConfig) normalized() ResourcePackDeliveryConfig {
	defaults := defaultResourcePackDeliveryConfig()
	if config.ChunkSize == 0 {
		config.ChunkSize = defaults.ChunkSize
	}
	if config.ChunkSendDelay == 0 {
		config.ChunkSendDelay = defaults.ChunkSendDelay
	} else if config.ChunkSendDelay < 0 {
		config.ChunkSendDelay = 0
	}
	return config
}
