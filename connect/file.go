package connect

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/twindebank/garmin-settings/garmin"
)

// FileKind is something Garmin can hand out as a file.
type FileKind string

const (
	FileActivity FileKind = "activity"
	FileCourse   FileKind = "course"
	FileWorkout  FileKind = "workout"
)

// FileFormat is a file type, named by its extension.
type FileFormat string

const (
	FormatFIT FileFormat = "fit"
	FormatGPX FileFormat = "gpx"
	FormatTCX FileFormat = "tcx"
	FormatKML FileFormat = "kml"
	FormatCSV FileFormat = "csv"
)

// maxRecordingBytes stops a damaged or hostile archive from filling memory. A day-long activity is under 20 MB.
const maxRecordingBytes = 100 << 20

// ErrFormat is returned for a kind Garmin does not offer in the format asked for.
var ErrFormat = errors.New("Garmin does not offer that format")

// DownloadParams is the input to Download.
type DownloadParams struct {
	Kind   FileKind
	ID     int64
	Format FileFormat
}

// Download fetches an activity, course or workout as a file.
func (c *Client) Download(ctx context.Context, params DownloadParams) ([]byte, error) {
	route, err := downloadRoute(params)
	if err != nil {
		return nil, err
	}
	content, err := c.api.Do(ctx, garmin.Request{Method: http.MethodGet, Path: route.Path, Query: route.Query, Accept: "*/*"})
	if err != nil {
		return nil, err
	}
	if params.Kind == FileActivity && params.Format == FormatFIT {
		return unzipRecording(content)
	}
	return content, nil
}

// --- helpers ---

func downloadRoute(params DownloadParams) (Route, error) {
	switch params.Kind {
	case FileActivity:
		switch params.Format {
		case FormatFIT:
			return Route{Path: fmt.Sprintf("/download-service/files/activity/%d", params.ID)}, nil
		case FormatGPX, FormatTCX, FormatKML, FormatCSV:
			return Route{Path: fmt.Sprintf("/download-service/export/%s/activity/%d", params.Format, params.ID)}, nil
		}
	case FileCourse:
		switch params.Format {
		case FormatGPX:
			return Route{Path: fmt.Sprintf("/course-service/course/gpx/%d", params.ID)}, nil
		case FormatFIT:
			return Route{
				Path:  fmt.Sprintf("/course-service/course/fit/%d/0", params.ID),
				Query: url.Values{"elevation": {"true"}},
			}, nil
		}
	case FileWorkout:
		if params.Format == FormatFIT {
			return Route{Path: fmt.Sprintf("/workout-service/workout/FIT/%d", params.ID)}, nil
		}
	}
	return Route{}, fmt.Errorf("%w: %s as %s", ErrFormat, params.Kind, params.Format)
}

// unzipRecording takes the recording out of the archive Garmin wraps it in.
func unzipRecording(archive []byte) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("open the activity archive: %w", err)
	}
	// An activity imported from a GPX or TCX file has no FIT recording, and its archive holds that file.
	var names []string
	var recording *zip.File
	for _, file := range reader.File {
		names = append(names, file.Name)
		if recording == nil && strings.EqualFold(path.Ext(file.Name), ".fit") {
			recording = file
		}
	}
	if recording == nil {
		return nil, fmt.Errorf("the activity has no FIT recording, only: %s", strings.Join(names, ", "))
	}
	file, err := recording.Open()
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", recording.Name, err)
	}
	content, err := io.ReadAll(io.LimitReader(file, maxRecordingBytes+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, fmt.Errorf("read %s: %w", recording.Name, err)
	}
	if len(content) > maxRecordingBytes {
		return nil, fmt.Errorf("%s is over %d MB", recording.Name, maxRecordingBytes>>20)
	}
	return content, nil
}
