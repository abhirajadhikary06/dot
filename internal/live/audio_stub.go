//go:build windows || android

package live

import (
	"errors"

	"github.com/pion/webrtc/v4"
)

// Microphone audio needs C libraries (miniaudio, libopus), which the
// Windows cross-compile and the Android NDK builds don't carry. On those
// platforms the mic is unavailable: turning it on reports that, and
// incoming audio is ignored. macOS and Linux use audio.go instead.
var errNoMic = errors.New("microphone audio is not available on this platform")

type mic struct{}

func newMic() *mic { return &mic{} }

func (m *mic) start() error { return errNoMic }

func (m *mic) shutdown() {}

func (m *mic) setOn(bool) {}

func (m *mic) addSend(*webrtc.PeerConnection) error { return errNoMic }

func (m *mic) receive(*webrtc.TrackRemote) {}
