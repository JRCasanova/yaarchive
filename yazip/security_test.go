package yazip

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckTotalSize(t *testing.T) {
	testCases := []struct {
		name        string
		accumulated int64
		limit       int64
		expectsErr  bool
		errContains string
	}{
		{
			name:        "no limit when zero",
			accumulated: 1_000,
			limit:       0,
			expectsErr:  false,
		},
		{
			name:        "below limit",
			accumulated: 99,
			limit:       100,
			expectsErr:  false,
		},
		{
			name:        "equal to limit",
			accumulated: 100,
			limit:       100,
			expectsErr:  false,
		},
		{
			name:        "above limit returns error",
			accumulated: 101,
			limit:       100,
			expectsErr:  true,
			errContains: "total size limit exceeded",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			err := checkTotalSize(tc.accumulated, tc.limit)
			if tc.expectsErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tc.errContains)
				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestCheckFileCount(t *testing.T) {
	testCases := []struct {
		name        string
		count       int
		limit       int
		expectsErr  bool
		errContains string
	}{
		{
			name:       "no limit when zero",
			count:      10,
			limit:      0,
			expectsErr: false,
		},
		{
			name:       "below limit",
			count:      4,
			limit:      5,
			expectsErr: false,
		},
		{
			name:       "equal to limit",
			count:      5,
			limit:      5,
			expectsErr: false,
		},
		{
			name:        "above limit returns error",
			count:       6,
			limit:       5,
			expectsErr:  true,
			errContains: "file count limit exceeded",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			err := checkFileCount(tc.count, tc.limit)
			if tc.expectsErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tc.errContains)
				return
			}

			assert.NoError(t, err)
		})
	}
}
