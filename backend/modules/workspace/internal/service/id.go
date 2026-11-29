package service

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"sync"
	"time"
)

const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// TimeOrderedIDs generates lexicographically increasing IDs within one process.
type TimeOrderedIDs struct {
	mu      sync.Mutex
	millis  uint64
	entropy [10]byte
}

func (g *TimeOrderedIDs) NewID() (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := uint64(time.Now().UnixMilli())
	if now > g.millis {
		var entropy [10]byte
		if _, err := rand.Read(entropy[:]); err != nil {
			return "", err
		}
		g.millis, g.entropy = now, entropy
	} else {
		entropy := g.entropy
		for i := len(entropy) - 1; i >= 0; i-- {
			entropy[i]++
			if entropy[i] != 0 {
				g.entropy = entropy
				break
			}
			if i == 0 {
				return "", errors.New("workspace ID entropy exhausted for this millisecond")
			}
		}
	}

	var encoded [26]byte
	millis := g.millis
	for i := 9; i >= 0; i-- {
		encoded[i] = alphabet[millis&31]
		millis >>= 5
	}
	base32.NewEncoding(alphabet).Encode(encoded[10:], g.entropy[:])
	return "ws_" + string(encoded[:]), nil
}
