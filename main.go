package resampler

import "math"

func Resample(source []int16, sampleRate int, targetSampleRate int) []int16 {
	if sampleRate == targetSampleRate {
		return source
	}

	ratio := float64(targetSampleRate) / float64(sampleRate)
	N := len(source)
	dft := make([]complex128, N)

	for k := range N {
		for n := range N {
			angle := 2 * math.Pi * float64(k) * float64(n) / float64(N)
			dft[k] += complex(float64(source[n]) * math.Cos(angle), 0) - complex(0, float64(source[n]) * math.Sin(angle))
		}
	}

	newSize := int(math.Round(float64(N) * ratio))
	resampled := make([]complex128, newSize)

	for k := range newSize {
		origK := int(math.Round(float64(k) / ratio))
		if origK < N {
            resampled[k] = dft[origK]
		}
	}

	resampledInt16 := make([]int16, newSize)

	for n := range newSize {
		var value float64
		for k := range newSize {
			angle := 2 * math.Pi * float64(k) * float64(n) / float64(newSize)
			value += real(resampled[k]) * math.Cos(angle) - imag(resampled[k]) * math.Sin(angle)
		}
		value /= float64(newSize)
		resampledInt16[n] = int16(math.Round(value))
	}

	return resampledInt16
}
