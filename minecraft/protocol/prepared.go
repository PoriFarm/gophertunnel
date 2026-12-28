package protocol

import "bytes"

// Prepared is a slice as Slice writes it, made once and sent to any number of players. The block and item
// lists of a server are the same for every player and take most of the time it costs to write a login.
type Prepared []byte

// Prepare writes x the way Slice does. The elements of x must not change afterwards: the bytes are what
// players get, whatever becomes of x.
func Prepare[T any, S ~*[]T, A PtrMarshaler[T]](x S) Prepared {
	var b bytes.Buffer
	Slice[T, S, A](NewWriter(&b, 0), x)
	return b.Bytes()
}

// SliceOrPrepared writes p if it is set and r is the Writer of this protocol version. It otherwise does what
// Slice does, so that reading and the writers of other versions go by x.
func SliceOrPrepared[T any, S ~*[]T, A PtrMarshaler[T]](r IO, x S, p Prepared) {
	if w, ok := r.(*Writer); ok && p != nil {
		raw := []byte(p)
		w.Bytes(&raw)
		return
	}
	Slice[T, S, A](r, x)
}
