package main

import (
	"encoding/binary"
	"errors"
	"math"
)

// decodeWAV reads a PCM or float WAV file and returns 16 kHz mono float32 PCM.
func decodeWAV(data []byte) ([]float32, error) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, errors.New("not a WAV file")
	}
	var (
		format, channels, bits int
		rate                   int
		pcm                    []byte
	)
	for off := 12; off+8 <= len(data); {
		id := string(data[off : off+4])
		size := int(binary.LittleEndian.Uint32(data[off+4:]))
		body := off + 8
		if size < 0 || body+size > len(data) {
			size = len(data) - body
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return nil, errors.New("WAV format chunk is too short")
			}
			format = int(binary.LittleEndian.Uint16(data[body:]))
			channels = int(binary.LittleEndian.Uint16(data[body+2:]))
			rate = int(binary.LittleEndian.Uint32(data[body+4:]))
			bits = int(binary.LittleEndian.Uint16(data[body+14:]))
			if format == 0xFFFE && size >= 26 {
				format = int(binary.LittleEndian.Uint16(data[body+24:]))
			}
		case "data":
			pcm = data[body : body+size]
		}
		off = body + size + size&1
	}
	if (format != 1 && format != 3) || channels < 1 || rate <= 0 || len(pcm) == 0 {
		return nil, errors.New("unsupported or empty WAV file")
	}
	if format == 3 && bits != 32 {
		return nil, errors.New("unsupported float WAV")
	}
	if format == 1 && bits != 8 && bits != 16 && bits != 24 && bits != 32 {
		return nil, errors.New("unsupported PCM bit depth")
	}
	frame := channels * bits / 8
	frames := len(pcm) / frame
	if frames == 0 {
		return nil, errors.New("WAV has no audio")
	}
	mono := make([]float32, frames)
	for f := range frames {
		var sum float64
		for c := range channels {
			off := f*frame + c*(bits/8)
			var v float64
			switch {
			case format == 3:
				v = float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[off:])))
			case bits == 8:
				v = (float64(pcm[off]) - 128) / 128
			case bits == 16:
				v = float64(int16(binary.LittleEndian.Uint16(pcm[off:]))) / 32768
			case bits == 24:
				x := int32(pcm[off]) | int32(pcm[off+1])<<8 | int32(pcm[off+2])<<16
				if x&0x800000 != 0 {
					x |= ^0xffffff
				}
				v = float64(x) / 8388608
			case bits == 32:
				v = float64(int32(binary.LittleEndian.Uint32(pcm[off:]))) / 2147483648
			}
			sum += v
		}
		mono[f] = float32(sum / float64(channels))
	}
	return resamplePCM(mono, rate, speechSampleRate), nil
}

// resamplePCM converts mono float32 PCM to toRate Hz with linear interpolation.
func resamplePCM(in []float32, fromRate, toRate int) []float32 {
	maxOut := maxRecordSeconds * toRate
	if fromRate == toRate {
		return in[:min(len(in), maxOut)]
	}
	outLen := min(int(float64(len(in))*float64(toRate)/float64(fromRate)), maxOut)
	out := make([]float32, outLen)
	step := float64(fromRate) / float64(toRate)
	for i := range out {
		pos := float64(i) * step
		j := int(pos)
		frac := float32(pos - float64(j))
		a := in[min(j, len(in)-1)]
		b := in[min(j+1, len(in)-1)]
		out[i] = a + (b-a)*frac
	}
	return out
}
