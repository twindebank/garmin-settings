package connect_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/twindebank/garmin-settings/connect"
)

func TestClient_ImportCourse(t *testing.T) {
	params := connect.ImportCourseParams{
		FileName: "loop.gpx", Content: []byte("<gpx/>"), Name: "Loop", Sport: connect.CourseTrailRunning,
	}

	t.Run("saves the points Garmin read from the file as a private course", func(t *testing.T) {
		client, server := newClient(t, map[string]string{
			"POST /course-service/course/import": `{"geoPoints":[{"latitude":10,"longitude":20,"elevation":null},{"latitude":10,"longitude":20,"elevation":5},{"latitude":10.01,"longitude":20,"elevation":null}]}`,
			"POST /course-service/course":        `{"courseId":9,"courseName":"Loop","distanceMeter":1112,"elevationGainMeter":3,"elevationLossMeter":4}`,
		})

		course, err := client.ImportCourse(context.Background(), params)

		require.NoError(t, err)
		require.Equal(t, connect.Course{ID: 9, Name: "Loop", DistanceMetres: 1112, AscentMetres: 3, DescentMetres: 4}, course)
		require.Contains(t, server.requests[0].contentType, "multipart/form-data")
		require.Contains(t, server.requests[0].body, `name="file"; filename="loop.gpx"`)

		var saved struct {
			RulePK         int     `json:"rulePK"`
			ActivityTypePk int     `json:"activityTypePk"`
			DistanceMeter  float64 `json:"distanceMeter"`
			GeoPoints      []struct {
				Elevation float64 `json:"elevation"`
				Distance  float64 `json:"distance"`
			} `json:"geoPoints"`
		}
		require.NoError(t, json.Unmarshal([]byte(server.requests[1].body), &saved))
		require.Equal(t, 2, saved.RulePK)
		require.Equal(t, 6, saved.ActivityTypePk)
		require.InDelta(t, 1112, saved.DistanceMeter, 1)
		require.Len(t, saved.GeoPoints, 3)
		for i, point := range saved.GeoPoints {
			require.Equal(t, 5.0, point.Elevation, "a missing height takes its neighbour's, point %d", i)
		}
		require.InDelta(t, 1112, saved.GeoPoints[2].Distance, 1)
	})

	t.Run("saves nothing when the file has no track", func(t *testing.T) {
		client, server := newClient(t, map[string]string{"POST /course-service/course/import": `{"geoPoints":[]}`})

		_, err := client.ImportCourse(context.Background(), params)

		require.EqualError(t, err, "Garmin found no track in the file")
		require.Len(t, server.requests, 1)
	})

	t.Run("reports every problem at once", func(t *testing.T) {
		client, _ := newClient(t, nil)
		swim := params
		swim.Sport, swim.Name = "swimming", ""

		_, err := client.ImportCourse(context.Background(), swim)

		require.EqualError(t, err, "Garmin courses have no sport \"swimming\"\na course needs a name")
	})
}
