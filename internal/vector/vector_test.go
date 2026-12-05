package vector

import "testing"

func TestVectorValidate(t *testing.T) {
	tests := []struct {
		name        string
		vector      Vector
		expectedDim int
		wantErr     bool
	}{
		{
			name:        "valid vector",
			vector:      Vector{1, 2, 3},
			expectedDim: 3,
			wantErr:     false,
		},
		{
			name:        "dimension mismatch",
			vector:      Vector{1, 2},
			expectedDim: 3,
			wantErr:     true,
		},
		{
			name:        "zero expected dimension",
			vector:      Vector{},
			expectedDim: 0,
			wantErr:     true,
		},
		{
			name:        "negative expected dimension",
			vector:      Vector{1, 2},
			expectedDim: -1,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.vector.Validate(tt.expectedDim)

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
