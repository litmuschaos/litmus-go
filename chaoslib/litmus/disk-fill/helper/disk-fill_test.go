package helper

import (
	"testing"

	experimentTypes "github.com/litmuschaos/litmus-go/pkg/generic/disk-fill/types"
	"k8s.io/apimachinery/pkg/api/resource"
)

func TestLimitKiB(t *testing.T) {
	tests := []struct {
		limit string
		want  int64
	}{
		{limit: "100Mi", want: 102400},
		{limit: "1Gi", want: 1048576},
		{limit: "1G", want: 976562},
		{limit: "0", want: 0},
	}
	for _, tt := range tests {
		q := resource.MustParse(tt.limit)
		if got := limitKiB(&q); got != tt.want {
			t.Errorf("limitKiB(%s) = %d, want %d", tt.limit, got, tt.want)
		}
	}
}

func TestWritableLayerBytesFromCrictl(t *testing.T) {
	tests := []struct {
		name    string
		out     string
		want    int64
		wantErr bool
	}{
		{
			name: "uint64 as a string, as crictl prints it",
			out:  `{"stats":[{"attributes":{"id":"abc"},"writableLayer":{"timestamp":"1","fsId":{"mountpoint":"/var/lib/containerd"},"usedBytes":{"value":"31457280"},"inodesUsed":{"value":"3"}}}]}`,
			want: 31457280,
		},
		{
			name: "uint64 as a number",
			out:  `{"stats":[{"writableLayer":{"usedBytes":{"value":8192}}}]}`,
			want: 8192,
		},
		{name: "no stats", out: `{"stats":[]}`, wantErr: true},
		{name: "no writable layer", out: `{"stats":[{"attributes":{"id":"abc"}}]}`, wantErr: true},
		{name: "not JSON", out: `FATA[0000] container not found`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := writableLayerBytesFromCrictl([]byte(tt.out))
			if (err != nil) != tt.wantErr {
				t.Fatalf("writableLayerBytesFromCrictl() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("writableLayerBytesFromCrictl() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestWritableLayerBytesFromDocker(t *testing.T) {
	if got, err := writableLayerBytesFromDocker([]byte("31457280\n")); err != nil || got != 31457280 {
		t.Errorf("writableLayerBytesFromDocker() = %d, %v, want 31457280", got, err)
	}
	if _, err := writableLayerBytesFromDocker([]byte("<no value>\n")); err == nil {
		t.Error("writableLayerBytesFromDocker() accepted a non-number")
	}
}

// The used size is subtracted from the share of the limit to fill, all in KiB.
func TestGetSizeToBeFilled(t *testing.T) {
	details := &experimentTypes.ExperimentDetails{FillPercentage: "80", EphemeralStorageMebibytes: "500"}
	if got := getSizeToBeFilled(details, 30720, 102400); got != 51200 {
		t.Errorf("80%% of a 100Mi limit with 30Mi used: got %d KiB, want 51200", got)
	}
	if got := getSizeToBeFilled(details, 0, 102400); got != 81920 {
		t.Errorf("80%% of a 100Mi limit with nothing used: got %d KiB, want 81920", got)
	}
	if got := getSizeToBeFilled(details, 1024, 0); got != 510976 {
		t.Errorf("500 MiB without a limit, 1Mi used: got %d KiB, want 510976", got)
	}
}
