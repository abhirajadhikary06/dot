//go:build !android && (!windows || amd64)

package live

import (
	"sync"
	"time"

	"github.com/gen2brain/malgo"
	"github.com/hraban/opus"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// Microphone audio for live rooms, entirely on the desktop: miniaudio
// captures and plays sound on macOS, Windows and Linux; libopus encodes and
// decodes; the audio rides the room's existing Pion (WebRTC) connection as
// an audio track next to the strokes data channel. No server involved.
//
// The microphone is off by default. An audio track is attached to every
// peer connection when it is created so SDP always negotiates audio;
// SetMic(true) opens capture and begins sending without needing SDP
// renegotiation. Muting stops sending but keeps playing others.

const (
	audioRate     = 48000
	audioChannels = 1
	frameSamples  = 960 // 20 ms at 48 kHz
	frameDuration = 20 * time.Millisecond
	maxPcm        = 2880 // biggest Opus frame: 60 ms at 48 kHz
)

type rxTrack struct {
	q       chan []int16
	pending []int16 // audio thread only: leftover samples from a partial frame
}

// mic is one session's audio: a single capture/playback device, one Opus
// encoder for sending, and one decoder + jitter queue per incoming track.
type mic struct {
	mu      sync.Mutex
	ctx     *malgo.AllocatedContext
	dev     *malgo.Device
	enc     *opus.Encoder
	sinks   map[*webrtc.PeerConnection]*webrtc.TrackLocalStaticSample
	tracks  map[*webrtc.TrackRemote]*rxTrack
	capBuf  []int16 // audio thread only: accumulates capture samples to frameSamples
	on      bool    // unmuted: captured audio is being sent
	started bool    // the audio device is running
	duplex  bool    // true if capture + playback, false if playback-only
}

func newMic() *mic {
	return &mic{
		sinks:  map[*webrtc.PeerConnection]*webrtc.TrackLocalStaticSample{},
		tracks: map[*webrtc.TrackRemote]*rxTrack{},
	}
}

// start lazily opens the audio device; safe to call repeatedly.
// If needCapture is false and opening a Duplex device fails (for example
// because no microphone is attached or permission was denied), it falls
// back to a Playback-only device so the user can still hear others.
func (m *mic) start(needCapture bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started {
		if !needCapture || m.duplex {
			return nil
		}
		// Upgrade from playback-only to duplex now that the user enabled the mic.
		m.stopDeviceLocked()
	}
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, func(string) {})
	if err != nil {
		return err
	}
	var enc *opus.Encoder
	if needCapture {
		enc, err = opus.NewEncoder(audioRate, audioChannels, opus.AppVoIP)
		if err != nil {
			_ = ctx.Uninit()
			ctx.Free()
			return err
		}
	}

	openDev := func(dt malgo.DeviceType) (*malgo.Device, error) {
		cfg := malgo.DefaultDeviceConfig(dt)
		cfg.SampleRate = audioRate
		cfg.Playback.Format = malgo.FormatS16
		cfg.Playback.Channels = audioChannels
		if dt == malgo.Duplex {
			cfg.Capture.Format = malgo.FormatS16
			cfg.Capture.Channels = audioChannels
		}
		cfg.Alsa.NoMMap = 1
		dev, err := malgo.InitDevice(ctx.Context, cfg, malgo.DeviceCallbacks{Data: m.onAudio})
		if err != nil {
			return nil, err
		}
		if err := dev.Start(); err != nil {
			dev.Uninit()
			return nil, err
		}
		return dev, nil
	}

	isDuplex := true
	dev, err := openDev(malgo.Duplex)
	if err != nil && !needCapture {
		isDuplex = false
		dev, err = openDev(malgo.Playback)
	}
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return err
	}
	if enc == nil {
		enc, _ = opus.NewEncoder(audioRate, audioChannels, opus.AppVoIP)
	}
	m.ctx, m.dev, m.enc, m.started, m.duplex = ctx, dev, enc, true, isDuplex
	return nil
}

func (m *mic) stopDeviceLocked() {
	if m.dev != nil {
		_ = m.dev.Stop()
		m.dev.Uninit()
		m.dev = nil
	}
	if m.ctx != nil {
		_ = m.ctx.Uninit()
		m.ctx.Free()
		m.ctx = nil
	}
	m.started, m.duplex = false, false
}

// shutdown stops the device and releases the audio context.
func (m *mic) shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopDeviceLocked()
	m.on = false
}

// setOn unmutes (sends the microphone) or mutes (stops sending).
func (m *mic) setOn(on bool) {
	m.mu.Lock()
	m.on = on
	m.mu.Unlock()
}

// addSend adds an audio track to a link's peer connection. Call before the
// offer or answer is created, so the SDP always negotiates audio.
func (m *mic) addSend(pc *webrtc.PeerConnection) error {
	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeOpus,
			ClockRate: audioRate,
			// Opus SDP uses two channels even though the PCM is mono.
			Channels:    2,
			SDPFmtpLine: "minptime=10;useinbandfec=1",
		},
		"audio", "dot! microphone")
	if err != nil {
		return err
	}
	if _, err := pc.AddTrack(track); err != nil {
		return err
	}
	m.mu.Lock()
	m.sinks[pc] = track
	on := m.on
	m.mu.Unlock()
	if on {
		return m.start(true)
	}
	return nil
}

// removeSend drops a peer connection's audio sink when the link closes.
func (m *mic) removeSend(pc *webrtc.PeerConnection) {
	m.mu.Lock()
	delete(m.sinks, pc)
	m.mu.Unlock()
}

// receive plays one incoming audio track: Opus decode into the speakers.
func (m *mic) receive(track *webrtc.TrackRemote) {
	dec, err := opus.NewDecoder(audioRate, audioChannels)
	if err != nil {
		return
	}
	rt := &rxTrack{q: make(chan []int16, 16)}
	m.mu.Lock()
	m.tracks[track] = rt
	m.mu.Unlock()

	_ = m.start(false)

	go func() {
		defer func() {
			m.mu.Lock()
			delete(m.tracks, track)
			m.mu.Unlock()
		}()
		pcm := make([]int16, maxPcm)
		for {
			pkt, _, err := track.ReadRTP()
			if err != nil {
				return
			}
			n, err := dec.Decode(pkt.Payload, pcm)
			if err != nil || n == 0 {
				continue
			}
			frame := make([]int16, n)
			copy(frame, pcm[:n])
			select {
			case rt.q <- frame:
			default: // speakers lagging: drop oldest frame rather than piling up
				select {
				case <-rt.q:
				default:
				}
				select {
				case rt.q <- frame:
				default:
				}
			}
		}
	}()
}

// onAudio is miniaudio's callback, on the audio thread: play what others
// sent, and encode and send the microphone when unmuted.
func (m *mic) onAudio(out, in []byte, frames uint32) {
	m.play(out, frames)

	m.mu.Lock()
	on := m.on
	enc := m.enc
	m.mu.Unlock()
	if !on || enc == nil || len(in) == 0 {
		m.capBuf = m.capBuf[:0]
		return
	}
	// Accumulate captured samples across callbacks: OS backends (e.g. WASAPI
	// 480 frames, CoreAudio 512 frames) often deliver fewer than frameSamples
	// (960) per callback.
	m.capBuf = appendBytesToPcm(m.capBuf, in)
	if len(m.capBuf) < frameSamples {
		return
	}
	buf := make([]byte, 4000)
	for len(m.capBuf) >= frameSamples {
		frame := m.capBuf[:frameSamples]
		n, err := enc.Encode(frame, buf)
		copy(m.capBuf, m.capBuf[frameSamples:])
		m.capBuf = m.capBuf[:len(m.capBuf)-frameSamples]
		if err != nil || n == 0 {
			continue
		}
		m.mu.Lock()
		sinks := make([]*webrtc.TrackLocalStaticSample, 0, len(m.sinks))
		for _, t := range m.sinks {
			sinks = append(sinks, t)
		}
		m.mu.Unlock()
		for _, t := range sinks {
			// each track gets its own copy: packets may be sent later
			data := append([]byte(nil), buf[:n]...)
			_ = t.WriteSample(media.Sample{Data: data, Duration: frameDuration})
		}
	}
}

// play mixes all active incoming audio tracks into out, or silence when idle.
func (m *mic) play(out []byte, frames uint32) {
	if len(out) == 0 {
		return
	}
	need := int(frames)
	if max := len(out) / 2; need > max {
		need = max
	}
	if need == 0 {
		return
	}

	m.mu.Lock()
	tracks := make([]*rxTrack, 0, len(m.tracks))
	for _, rt := range m.tracks {
		tracks = append(tracks, rt)
	}
	m.mu.Unlock()

	if len(tracks) == 0 {
		clear(out[:need*2])
		return
	}

	mix := make([]int32, need)
	for _, rt := range tracks {
		for pos := 0; pos < need; {
			if len(rt.pending) == 0 {
				select {
				case b := <-rt.q:
					rt.pending = b
				default:
					pos = need
					continue
				}
			}
			n := need - pos
			if n > len(rt.pending) {
				n = len(rt.pending)
			}
			for i := 0; i < n; i++ {
				mix[pos+i] += int32(rt.pending[i])
			}
			pos += n
			rt.pending = rt.pending[n:]
		}
	}

	for i, v := range mix {
		if v > 32767 {
			v = 32767
		} else if v < -32768 {
			v = -32768
		}
		s := int16(v)
		out[2*i], out[2*i+1] = byte(s), byte(s>>8)
	}
}

func appendBytesToPcm(dst []int16, b []byte) []int16 {
	n := len(b) / 2
	for i := 0; i < n; i++ {
		dst = append(dst, int16(b[2*i])|int16(b[2*i+1])<<8)
	}
	return dst
}
