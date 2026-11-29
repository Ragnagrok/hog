package main

// Hog.Audio, as love.audio: sounds read whole from WAV, Ogg Vorbis or MP3
// files, played from the start.

import (
	"bytes"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

const hog_sampleRate = 44100

var hog_audio *audio.Context

// The players that may be playing, for hog_stopAll: those that ended are
// let go at each play.
var hog_players []*audio.Player

type hog_Source struct {
	pcm     []byte
	player  *audio.Player
	looping bool
	volume  float64
}

func hog_newSource(path string) *hog_Source {
	if hog_audio == nil {
		hog_audio = audio.NewContext(hog_sampleRate)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		panic("Hog.Audio.newSource: " + err.Error())
	}
	var s io.Reader
	switch lower := strings.ToLower(path); {
	case strings.HasSuffix(lower, ".wav"):
		s, err = wav.DecodeWithSampleRate(hog_sampleRate, bytes.NewReader(b))
	case strings.HasSuffix(lower, ".ogg"):
		s, err = vorbis.DecodeWithSampleRate(hog_sampleRate, bytes.NewReader(b))
	case strings.HasSuffix(lower, ".mp3"):
		s, err = mp3.DecodeWithSampleRate(hog_sampleRate, bytes.NewReader(b))
	default:
		panic("Hog.Audio.newSource: " + path + ": not a .wav, .ogg or .mp3")
	}
	if err != nil {
		panic("Hog.Audio.newSource: " + path + ": " + err.Error())
	}
	pcm, err := io.ReadAll(s)
	if err != nil {
		panic("Hog.Audio.newSource: " + path + ": " + err.Error())
	}
	return &hog_Source{pcm: pcm, volume: 1}
}

// From the start, stopping it first if it is playing.
func hog_play(s *hog_Source) {
	if s.player != nil {
		s.player.Close()
	}
	if s.looping {
		s.player, _ = hog_audio.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(s.pcm), int64(len(s.pcm))))
	} else {
		s.player = hog_audio.NewPlayerFromBytes(s.pcm)
	}
	s.player.SetVolume(s.volume)
	s.player.Play()
	hog_players = slices.DeleteFunc(hog_players, func(p *audio.Player) bool { return !p.IsPlaying() })
	hog_players = append(hog_players, s.player)
}

// Every sound stops: the game failed.
func hog_stopAll() {
	for _, p := range hog_players {
		p.Pause()
	}
}

func hog_stop(s *hog_Source) {
	if s.player != nil {
		s.player.Pause()
	}
}

func hog_isPlaying(s *hog_Source) bool { return s.player != nil && s.player.IsPlaying() }

func hog_setVolume(s *hog_Source, v float64) {
	s.volume = v
	if s.player != nil {
		s.player.SetVolume(v)
	}
}

func hog_setLooping(s *hog_Source, on bool) { s.looping = on }
