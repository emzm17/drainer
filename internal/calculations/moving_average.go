package calculations

type MovingAverage struct {
	Window  int
	Samples map[string][]float64
}

func NewMovingAverage(window int) *MovingAverage {
	return &MovingAverage{
		Window:  window,
		Samples: make(map[string][]float64),
	}
}

func (m *MovingAverage) Add(nodeName string, value float64) {
	m.Samples[nodeName] = append(m.Samples[nodeName], value)

	if len(m.Samples[nodeName]) > m.Window {
		m.Samples[nodeName] = m.Samples[nodeName][1:]
	}
}

func (m *MovingAverage) Average(nodeName string) float64 {
	samples := m.Samples[nodeName]

	if len(samples) == 0 {
		return 0
	}

	var total float64

	for _, sample := range samples {
		total += sample
	}
	return total / float64(len(samples))
}
