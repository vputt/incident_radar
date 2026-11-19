package stats

import "testing"

func TestNearestRankP95(t *testing.T) {
	tests := []struct {
		name   string
		values []uint64
		want   uint64
	}{
		{
			name:   "size above float64 exact integer range",
			values: []uint64{(1 << 53) + 1},
			want:   (1 << 53) + 1,
		},
		{
			name:   "maximum uint64 size",
			values: []uint64{^uint64(0)},
			want:   ^uint64(0),
		},
		{
			name: "empty sample",
			want: 0,
		},
		{
			name:   "single value",
			values: []uint64{200},
			want:   200,
		},
		{
			name:   "example from task",
			values: []uint64{100, 200, 300, 400, 500},
			want:   500,
		},
		{
			name:   "values with repeated sizes",
			values: []uint64{500, 100, 200, 200, 300},
			want:   500,
		},
		{
			name: "twenty values use nineteenth rank",
			values: []uint64{
				1, 2, 3, 4, 5,
				6, 7, 8, 9, 10,
				11, 12, 13, 14, 15,
				16, 17, 18, 19, 20,
			},
			want: 19,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calculator := newNearestRank()
			for _, value := range tt.values {
				calculator.Add(value)
			}

			if got := calculator.P95(); got != (Decimal{whole: tt.want}) {
				t.Errorf("nearestRank.P95() = %v, want %v", got, tt.want)
			}
		})
	}
}
