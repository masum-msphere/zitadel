package group

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zitadel/zitadel/internal/zerrors"
)

func TestAttributeValue_MarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		value AttributeValue
		want  string
	}{
		{
			// The single value must stay an array, so consumers never have to
			// branch on how many values an attribute happens to have.
			name:  "single value stays an array",
			value: AttributeValue{"admin"},
			want:  `["admin"]`,
		},
		{
			name:  "multiple values",
			value: AttributeValue{"MS-US", "MS-CA"},
			want:  `["MS-US","MS-CA"]`,
		},
		{
			name:  "empty",
			value: AttributeValue{},
			want:  `[]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}

func TestAttributeValue_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		want    AttributeValue
		wantErr bool
	}{
		{
			// Values written before MarshalJSON always emitted arrays are still
			// stored as bare strings, in the eventstore and in the projection.
			name: "bare string, as written before the array change",
			json: `"admin"`,
			want: AttributeValue{"admin"},
		},
		{
			name: "array",
			json: `["MS-US","MS-CA"]`,
			want: AttributeValue{"MS-US", "MS-CA"},
		},
		{
			name: "empty array",
			json: `[]`,
			want: AttributeValue{},
		},
		{
			name:    "non-string scalar",
			json:    `42`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got AttributeValue
			err := json.Unmarshal([]byte(tt.json), &got)
			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, zerrors.IsErrorInvalidArgument(err))
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestAttributeValue_RoundTrip asserts that a value stored in the old bare
// string form reads back and re-emits as an array, which is what makes this
// change safe without migrating existing rows.
func TestAttributeValue_RoundTrip(t *testing.T) {
	var got AttributeValue
	require.NoError(t, json.Unmarshal([]byte(`"MS"`), &got))

	out, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, `["MS"]`, string(out))
}
