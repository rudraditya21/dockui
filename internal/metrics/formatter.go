package metrics

const gb = 1024 * 1024 * 1024

func (m Memory) UsedGB() float64 {
	return float64(m.Used) / gb
}

func (m Memory) TotalGB() float64 {
	return float64(m.Total) / gb
}
