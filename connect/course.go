package connect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"

	"github.com/twindebank/garmin-settings/garmin"
)

// CourseSport is the sport a course is for.
type CourseSport string

const (
	CourseRunning        CourseSport = "running"
	CourseTrailRunning   CourseSport = "trail_running"
	CourseCycling        CourseSport = "cycling"
	CourseRoadBiking     CourseSport = "road_biking"
	CourseGravelCycling  CourseSport = "gravel_cycling"
	CourseMountainBiking CourseSport = "mountain_biking"
	CourseHiking         CourseSport = "hiking"
	CourseWalking        CourseSport = "walking"
)

// courseSportIDs are Garmin's activity type ids, as activities.types returns them.
var courseSportIDs = map[CourseSport]int{
	CourseRunning:        1,
	CourseCycling:        2,
	CourseHiking:         3,
	CourseMountainBiking: 5,
	CourseTrailRunning:   6,
	CourseWalking:        9,
	CourseRoadBiking:     10,
	CourseGravelCycling:  143,
}

const (
	courseRulePrivate = 2
	courseSourceGPX   = 3

	maxCourseNameLength        = 128
	maxCourseDescriptionLength = 512
	earthRadiusMetres          = 6371000
)

// ImportCourseParams is the input to ImportCourse.
type ImportCourseParams struct {
	// FileName ends in .gpx, .tcx or .fit, which is how Garmin picks a parser.
	FileName    string
	Content     []byte
	Name        string
	Description string
	Sport       CourseSport
}

// Course is a saved course.
type Course struct {
	ID             int64   `json:"courseId"`
	Name           string  `json:"courseName"`
	DistanceMetres float64 `json:"distanceMeter"`
	AscentMetres   float64 `json:"elevationGainMeter"`
	DescentMetres  float64 `json:"elevationLossMeter"`
}

// ImportCourse saves a route file as a private course.
func (c *Client) ImportCourse(ctx context.Context, params ImportCourseParams) (Course, error) {
	var problems []error
	sportID, ok := courseSportIDs[params.Sport]
	if !ok {
		problems = append(problems, fmt.Errorf("Garmin courses have no sport %q", params.Sport))
	}
	if params.Name == "" {
		problems = append(problems, errors.New("a course needs a name"))
	}
	if len([]rune(params.Name)) > maxCourseNameLength {
		problems = append(problems, fmt.Errorf("a course name can have at most %d characters", maxCourseNameLength))
	}
	if len([]rune(params.Description)) > maxCourseDescriptionLength {
		problems = append(problems, fmt.Errorf("a course description can have at most %d characters", maxCourseDescriptionLength))
	}
	if len(problems) > 0 {
		return Course{}, errors.Join(problems...)
	}

	// Garmin parses the file without saving it. A course is only saved by sending the parsed points back.
	var parsed struct {
		Points []json.RawMessage `json:"geoPoints"`
	}
	upload := garmin.Request{
		Method: http.MethodPost,
		Path:   "/course-service/course/import",
		File:   &garmin.File{Name: params.FileName, Content: params.Content},
	}
	if err := c.api.DoJSON(ctx, upload, &parsed); err != nil {
		return Course{}, fmt.Errorf("send the route file: %w", err)
	}
	track, err := newCourseTrack(parsed.Points)
	if err != nil {
		return Course{}, err
	}

	var saved Course
	create := garmin.Request{Method: http.MethodPost, Path: "/course-service/course", Body: courseBody(params, sportID, track)}
	if err := c.api.DoJSON(ctx, create, &saved); err != nil {
		return Course{}, fmt.Errorf("save the course: %w", err)
	}
	return saved, nil
}

// --- helpers ---

type coursePoint struct {
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Elevation *float64 `json:"elevation"`
	Distance  *float64 `json:"distance"`
	Timestamp *float64 `json:"timestamp"`
}

type courseTrack struct {
	points         []coursePoint
	distanceMetres float64
}

func newCourseTrack(raw []json.RawMessage) (courseTrack, error) {
	if len(raw) < 2 {
		return courseTrack{}, errors.New("Garmin found no track in the file")
	}
	track := courseTrack{points: make([]coursePoint, len(raw))}
	for i, encoded := range raw {
		point := &track.points[i]
		if err := json.Unmarshal(encoded, point); err != nil {
			return courseTrack{}, fmt.Errorf("decode point %d: %w", i, err)
		}
		if i > 0 {
			track.distanceMetres += metresBetween(track.points[i-1], *point)
		}
		distance := track.distanceMetres
		point.Distance = &distance
	}
	fillElevations(track.points)
	return track, nil
}

// fillElevations gives a point with no height its neighbour's, since Garmin refuses a point without one. A zero would
// show as a cliff on the course's profile.
func fillElevations(points []coursePoint) {
	known := new(float64)
	if first := slices.IndexFunc(points, func(point coursePoint) bool { return point.Elevation != nil }); first >= 0 {
		known = points[first].Elevation
	}
	for i := range points {
		if points[i].Elevation == nil {
			points[i].Elevation = known
		}
		known = points[i].Elevation
	}
}

func courseBody(params ImportCourseParams, sportID int, track courseTrack) map[string]any {
	first := track.points[0]
	lowest, highest := first, first
	for _, point := range track.points {
		lowest.Latitude, highest.Latitude = min(lowest.Latitude, point.Latitude), max(highest.Latitude, point.Latitude)
		lowest.Longitude, highest.Longitude = min(lowest.Longitude, point.Longitude), max(highest.Longitude, point.Longitude)
	}
	return map[string]any{
		"courseName":     params.Name,
		"description":    params.Description,
		"rulePK":         courseRulePrivate,
		"sourceTypeId":   courseSourceGPX,
		"activityTypePk": sportID,
		"distanceMeter":  track.distanceMetres,
		"startPoint":     first,
		"boundingBox": map[string]any{
			"center": map[string]float64{
				"latitude":  (lowest.Latitude + highest.Latitude) / 2,
				"longitude": (lowest.Longitude + highest.Longitude) / 2,
			},
			"lowerLeft":           map[string]float64{"latitude": lowest.Latitude, "longitude": lowest.Longitude},
			"upperRight":          map[string]float64{"latitude": highest.Latitude, "longitude": highest.Longitude},
			"lowerLeftLatIsSet":   true,
			"lowerLeftLongIsSet":  true,
			"upperRightLatIsSet":  true,
			"upperRightLongIsSet": true,
		},
		"coursePoints":             []any{},
		"geoPoints":                track.points,
		"openStreetMap":            false,
		"matchedToSegments":        false,
		"hasShareableEvent":        false,
		"hasTurnDetectionDisabled": false,
		"includeLaps":              false,
		"elevationGainMeter":       0,
		"elevationLossMeter":       0,
	}
}

func metresBetween(from, to coursePoint) float64 {
	const radians = math.Pi / 180
	halfLatitude := (to.Latitude - from.Latitude) * radians / 2
	halfLongitude := (to.Longitude - from.Longitude) * radians / 2
	chord := math.Pow(math.Sin(halfLatitude), 2) +
		math.Cos(from.Latitude*radians)*math.Cos(to.Latitude*radians)*math.Pow(math.Sin(halfLongitude), 2)
	return 2 * earthRadiusMetres * math.Asin(math.Sqrt(chord))
}
