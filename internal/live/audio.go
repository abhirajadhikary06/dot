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
// The microphone is off by default. SetMic(true) starts capture; muting
// stops sending but keeps playing others. There is no echo cancellation
// yet, so keep the room muted unless you want to talk.

const (
	audioRate     = 48000
	audioChannels = 1
	frameSamples  = 960 // 20 ms at 48 kHz
	frameDuration = 20 * time.Millisecond
	maxPcm        = 2880 // biggest Opus frame: 60 ms at 48 kHz
)

// mic is one session's audio: a single capture/playback device, one Opus
// encoder for sending, one decoder per incoming track.
type mic struct {
	mu      sync.Mutex
	ctx     *malgo.AllocatedContext
	dev     *malgo.Device
	enc     *opus.Encoder
	decs    map[*webrtc.TrackRemote]*opus.Decoder
	sinks   map[*webrtc.TrackLocalStaticSample]struct{}
	playQ   chan []byte // decoded PCM waiting for the speakers
	pending []byte      // playback callback only: the rest of a partial buffer
	on      bool        // unmuted: captured audio is being sent
	started bool        // the audio device is running
}

func newMic() *mic {
	return &mic{
		decs:  map[*webrtc.TrackRemote]*opus.Decoder{},
		sinks: map[*webrtc.TrackLocalStaticSample]struct{}{},
		playQ: make(chan []byte, 64),
	}
}

// start lazily opens the audio device; safe to call repeatedly.
func (m *mic) start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started {
		return nil
	}
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, func(string) {})
	if err != nil {
		return err
	}
	enc, err := opus.NewEncoder(audioRate, audioChannels, opus.AppVoIP)
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return err
	}
	cfg := malgo.DefaultDeviceConfig(malgo.Duplex)
	cfg.SampleRate = audioRate
	cfg.Capture.Format = malgo.FormatS16
	cfg.Capture.Channels = audioChannels
	cfg.Playback.Format = malgo.FormatS16
	cfg.Playback.Channels = audioChannels
	cfg.Alsa.NoMMap = 1
	dev, err := malgo.InitDevice(ctx.Context, cfg, malgo.DeviceCallbacks{Data: m.onAudio})
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return err
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		_ = ctx.Uninit()
		ctx.Free()
		return err
	}
	m.ctx, m.dev, m.enc, m.started = ctx, dev, enc, true
	return nil
}

// shutdown stops the device and releases the audio context.
func (m *mic) shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()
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
	m.started, m.on = false, false
}

// setOn unmutes (sends the microphone) or mutes (sends silence).
func (m *mic) setOn(on bool) {
	m.mu.Lock()
	m.on = on
	m.mu.Unlock()
}

// addSend adds an audio track to a link's peer connection. Call before the
// offer or answer is created, so the SDP includes the audio.
func (m *mic) addSend(pc *webrtc.PeerConnection) error {
	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeOpus,
			ClockRate: audioRate,
			Channels:  audioChannels,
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
	m.sinks[track] = struct{}{}
	on := m.on
	m.mu.Unlock()
	if on {
		return m.start()
	}
	return nil
}

// receive plays one incoming audio track: Opus decode into the speakers.
func (m *mic) receive(track *webrtc.TrackRemote) {
	dec, err := opus.NewDecoder(audioRate, audioChannels)
	if err != nil {
		return
	}
	m.mu.Lock()
	m.decs[track] = dec
	m.mu.Unlock()
	if err := m.start(); err != nil {
		return
	}
	go func() {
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
			select {
			case m.playQ <- pcmBytes(pcm[:n]):
			default: // speakers lagging: drop rather than pile up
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
	m.mu.Unlock()
	if !on || len(in) == 0 {
		return
	}
	pcm := bytesToPcm(in)
	buf := make([]byte, 4000)
	for len(pcm) >= frameSamples {
		frame, rest := pcm[:frameSamples], pcm[frameSamples:]
		pcm = rest
		n, err := m.enc.Encode(frame, buf)
		if err != nil || n == 0 {
			continue
		}
		m.mu.Lock()
		sinks := make([]*webrtc.TrackLocalStaticSample, 0, len(m.sinks))
		for t := range m.sinks {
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

// play fills the output buffer from the queue, silence when nothing is queued.
func (m *mic) play(out []byte, frames uint32) {
	if len(out) == 0 {
		return
	}
	need := int(frames) * 2 // S16 mono, two bytes per sample
	if need > len(out) {
		need = len(out)
	}
	for pos := 0; pos < need; {
		if len(m.pending) == 0 {
			select {
			case b := <-m.playQ:
				m.pending = b
			default:
				for i := pos; i < need; i++ {
					out[i] = 0
				}
				return
			}
		}
		n := copy(out[pos:need], m.pending)
		pos += n
		m.pending = m.pending[n:]
	}
}

func bytesToPcm(b []byte) []int16 {
	pcm := make([]int16, len(b)/2)
	for i := range pcm {
		pcm[i] = int16(b[2*i]) | int16(b[2*i+1])<<8
	}
	return pcm
}

func pcmBytes(pcm []int16) []byte {
	b := make([]byte, len(pcm)*2)
	for i, s := range pcm {
		b[2*i], b[2*i+1] = byte(s), byte(s>>8)
	}
	return b
}
