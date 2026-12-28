package connect_test

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/connect"
)

func TestClient_Download(t *testing.T) {
	t.Run("takes an activity's recording out of its archive", func(t *testing.T) {
		client, _ := newClient(t, map[string]string{"GET /download-service/files/activity/5": zipOf(t, "5_ACTIVITY.fit", "recording")})

		content, err := client.Download(context.Background(), connect.DownloadParams{Kind: connect.FileActivity, ID: 5, Format: connect.FormatFIT})

		require.NoError(t, err)
		require.Equal(t, "recording", string(content))
	})

	t.Run("refuses an activity that was imported from another format", func(t *testing.T) {
		client, _ := newClient(t, map[string]string{"GET /download-service/files/activity/5": zipOf(t, "5.gpx", "<gpx/>")})

		_, err := client.Download(context.Background(), connect.DownloadParams{Kind: connect.FileActivity, ID: 5, Format: connect.FormatFIT})

		require.EqualError(t, err, "the activity has no FIT recording, only: 5.gpx")
	})

	t.Run("returns other formats as they are", func(t *testing.T) {
		client, _ := newClient(t, map[string]string{"GET /course-service/course/gpx/5": "<gpx/>"})

		content, err := client.Download(context.Background(), connect.DownloadParams{Kind: connect.FileCourse, ID: 5, Format: connect.FormatGPX})

		require.NoError(t, err)
		require.Equal(t, "<gpx/>", string(content))
	})

	t.Run("refuses a format Garmin does not have", func(t *testing.T) {
		client, _ := newClient(t, nil)

		_, err := client.Download(context.Background(), connect.DownloadParams{Kind: connect.FileWorkout, ID: 5, Format: connect.FormatGPX})

		require.EqualError(t, err, "Garmin does not offer that format: workout as gpx")
	})
}

// --- helpers ---

func zipOf(t *testing.T, name, content string) string {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	file, err := writer.Create(name)
	require.NoError(t, err)
	_, err = file.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return archive.String()
}
