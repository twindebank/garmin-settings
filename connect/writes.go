package connect

import "net/http"

// writes are the endpoints that change or erase something.
var writes = []Endpoint{
	// Activities.
	{
		Name: "activities.create", Effect: EffectChange, IDField: "activityId", Method: http.MethodPost, Path: "/activity-service/activity",
		Description: "Add an activity by hand.",
		Body:        `{"activityName":"Gym","activityTypeDTO":{"typeKey":"strength_training"},"accessControlRuleDTO":{"typeId":2,"typeKey":"private"},"timeZoneUnitDTO":{"unitKey":"Europe/London"},"metadataDTO":{"autoCalcCalories":true},"summaryDTO":{"startTimeLocal":"2026-01-31T18:00:00.000","distance":0,"duration":3600}} with distance in metres and duration in seconds`,
	},
	{
		Name: "activity.update", Effect: EffectChange, overwrites: replacesRecordedValues, IDField: "activityId", Method: http.MethodPut, Path: "/activity-service/activity/{activity_id}",
		Description: "Change some fields of an activity. Fields left out keep their value.",
		Body:        `an object with any of "activityName", "description", "eventTypeDTO":{"typeId":1,"typeKey":"race"}, "activityTypeDTO":{"typeId":1,"typeKey":"running","parentTypeId":17}, "metadataDTO":{"favorite":true}, "summaryDTO":{"directWorkoutFeel":75,"directWorkoutRpe":60}`,
	},
	{
		Name: "activity.set_exercise_sets", Effect: EffectErase, Method: http.MethodPut, Path: "/activity-service/activity/{activity_id}/exerciseSets",
		Description: "Replace every set of a strength activity. The recorded sets are lost.",
		Body:        `the whole object from activity.exercise_sets, edited`,
	},
	{
		Name: "activity.erase", Effect: EffectErase, Method: http.MethodDelete, Path: "/activity-service/activity/{activity_id}",
		Description: "Delete a recorded activity for good.",
	},

	// Workouts and the training calendar.
	{
		Name: "workouts.create", Effect: EffectChange, IDField: "workoutId", Method: http.MethodPost, Path: "/workout-service/workout",
		Description: "Save a workout given in Garmin's own format.",
		Body:        `the shape workouts.get returns, without workoutId`,
	},
	{
		Name: "workouts.update", Effect: EffectChange, overwrites: replacesSteps, IDField: "workoutId", Method: http.MethodPut, Path: "/workout-service/workout/{workout_id}", CurrentValueEndpoint: "workouts.get",
		Description: "Change a saved workout.",
		Body:        `the fields to change, such as {"workoutName":"New name"}. workoutSegments replaces every step, and sportType needs both its id and its key`,
	},
	{
		Name: "workouts.delete", Effect: EffectErase, Method: http.MethodDelete, Path: "/workout-service/workout/{workout_id}",
		Description: "Delete a saved workout and take it off the calendar.",
	},
	{
		Name: "workouts.schedule", Effect: EffectChange, Method: http.MethodPost, Path: "/workout-service/schedule/{workout_id}",
		Description: "Put a saved workout on a day.",
		Body:        `{"date":"2026-01-31"}`,
	},
	{
		Name: "workouts.unschedule", Effect: EffectChange, Method: http.MethodDelete, Path: "/workout-service/schedule/{schedule_id}",
		Description: "Take a workout off the calendar. The saved workout stays.",
	},
	{
		Name: "workouts.send_scheduled", Effect: EffectChange, Method: http.MethodPut, Path: "/workout-service/schedule/sendtodevices",
		Description: "Send every scheduled workout to the devices at their next sync.",
	},
	{
		Name: "devices.send", Effect: EffectChange, Method: http.MethodPost, Path: "/device-service/devicemessage/messages",
		Description: "Queue a workout for a device's next sync.",
		Body:        `[{"deviceId":123,"messageUrl":"workout-service/workout/FIT/456","messageType":"workouts","messageName":"Workout name","groupName":null,"priority":1,"fileType":"FIT","metaDataId":456}]`,
	},
	{
		Name: "calendar.create_note", Effect: EffectChange, IDField: "id", Method: http.MethodPost, Path: "/calendar-service/note",
		Description: "Add a note to a day.",
		Body:        `{"noteName":"Title","content":"Text","date":"2026-01-31"}`,
	},
	{
		Name: "calendar.update_note", Effect: EffectChange, overwrites: blanksCalendarNote, IDField: "id", Method: http.MethodPut, Path: "/calendar-service/note/{note_id}",
		Description: "Change a note.",
		Body:        `{"noteName":"Title","content":"Text","date":"2026-01-31"}`,
	},
	{
		Name: "calendar.delete_note", Effect: EffectErase, Method: http.MethodDelete, Path: "/calendar-service/note/{note_id}",
		Description: "Delete a note.",
	},
	{
		Name: "calendar.create_event", Effect: EffectChange, IDField: "id", Method: http.MethodPost, Path: "/calendar-service/event",
		Description: "Add a race or goal event.",
		Body:        `{"eventName":"10k race","date":"2026-01-31","eventType":"running","race":true,"location":"London","eventTimeLocal":{"startTimeHhMm":"09:30","timeZoneId":"Europe/London"},"completionTarget":{"value":10,"unit":"kilometer","unitType":"distance"},"note":"Text","eventPrivacy":{"label":"PRIVATE"}}`,
	},
	{
		Name: "calendar.update_event", Effect: EffectChange, IDField: "id", Method: http.MethodPut, Path: "/calendar-service/event/{event_id}", CurrentValueEndpoint: "calendar.event",
		Description: "Change a race or goal event.",
		Body:        `the fields to change, such as {"date":"2026-02-01"}`,
	},
	{
		Name: "calendar.delete_event", Effect: EffectErase, Method: http.MethodDelete, Path: "/calendar-service/event/{event_id}",
		Description: "Delete a race or goal event.",
	},

	// Health.
	{
		Name: "hydration.add", Effect: EffectChange, Method: http.MethodPut, Path: "/usersummary-service/usersummary/hydration/log",
		Description: "Log a drink. A negative amount takes one back.",
		Body:        `{"calendarDate":"2026-01-31","timestampLocal":"2026-01-31T09:00:00.000","valueInML":250}`,
	},
	{
		Name: "sleep.set_note", Effect: EffectChange, overwrites: blanksSleepNote, Method: http.MethodPut, Path: "/sleep-service/sleep/dailySleep/{date}/note",
		Description: "Write a note on a night's sleep.",
		Body:        `{"userNote":"Text"}`,
	},
	{
		Name: "sleep.delete_note", Effect: EffectErase, Method: http.MethodDelete, Path: "/sleep-service/sleep/dailySleep/{date}/note",
		Description: "Delete the note on a night's sleep.",
	},
	{
		Name: "lifestyle.log", Effect: EffectChange, Method: http.MethodPut, Path: "/lifestylelogging-service/dailyLog/{behaviour_id}/{date}",
		Description: "Log a behaviour on one day. Ids, subtypes and measurement types are in lifestyle.behaviours. Only a tracked behaviour shows up.",
		Body:        `{"logStatus":"YES","updateTimestamp":"2026-01-31T20:00:00.0","details":[{"subTypeId":1,"subTypeName":"","amount":2}]}. logStatus is YES or NO. details is only for a behaviour measured as a quantity, and leaves out subTypeId when it has no subtypes. amount is 1 to 25`,
	},
	{
		Name: "lifestyle.clear", Effect: EffectErase, Method: http.MethodDelete, Path: "/lifestylelogging-service/dailyLog/{behaviour_id}/{date}",
		Description: "Clear one behaviour's log on one day.",
	},
	{
		Name: "weight.add", Effect: EffectChange, Method: http.MethodPost, Path: "/weight-service/user-weight",
		Description: "Add a weigh-in.",
		Body:        `{"date":"2026-01-31","dateTimestamp":"2026-01-31T08:00:00.000","gmtTimestamp":"2026-01-31T08:00:00.000","unitKey":"kg","sourceType":"MANUAL","value":70.5}. dateTimestamp is local time and gmtTimestamp is the same moment in GMT`,
	},
	{
		Name: "weight.erase", Effect: EffectErase, Method: http.MethodDelete, Path: "/weight-service/weight/{date}/byversion/{sample_pk}",
		Description: "Delete a weigh-in for good.",
	},
	{
		Name: "blood_pressure.add", Effect: EffectChange, Method: http.MethodPost, Path: "/bloodpressure-service/bloodpressure",
		Description: "Add a blood pressure reading.",
		Body:        `{"measurementTimestampLocal":"2026-01-31T08:00:00.000","measurementTimestampGMT":"2026-01-31T08:00:00.000","systolic":120,"diastolic":80,"pulse":60,"sourceType":"MANUAL","notes":""}`,
	},
	{
		Name: "blood_pressure.erase", Effect: EffectErase, Method: http.MethodDelete, Path: "/bloodpressure-service/bloodpressure/{date}/{version}",
		Description: "Delete a blood pressure reading for good.",
	},

	// Goals and zones.
	{
		Name: "goals.create", Effect: EffectChange, IDField: "id", Method: http.MethodPost, Path: "/goal-service/goal/goal",
		Description: "Set an activity goal.",
		Body:        `{"name":"Run 50 km","activityType":"running","period":"thirty_days","type":"distance_accumulation","startDate":"2026-01-31","distanceInMeters":50000,"privacy":"private"}. type is distance_accumulation, duration_accumulation with durationInSeconds, energy_accumulation with caloriesInKiloCalories, or count_accumulation with numberOfActivities. period is seven_days, thirty_days, one_month (starting on the 1st) or annual`,
	},
	{
		Name: "goals.delete", Effect: EffectErase, Method: http.MethodDelete, Path: "/goal-service/goal/goal/{goal_id}",
		Description: "Delete an activity goal.",
	},
	{
		Name: "goals.set_daily", Effect: EffectChange, Method: http.MethodPut, Path: "/goal-service/goal/user/effective/{goal}/{date}",
		Description: "Set a daily goal from a date on. goal is intensity-minutes, floors-climbed or hydration.",
		Body:        `{"goalValue":150,"goalType":"INTENSITY_MINUTES"}. goalType is INTENSITY_MINUTES, FLOORS_CLIMBED or HYDRATION, matching goal`,
	},
	{
		Name: "steps.set_goal", Effect: EffectChange, Method: http.MethodPut, Path: "/wellness-service/wellness/wellness-goals/consolidated/steps/{date}", CurrentValueEndpoint: "steps.goal",
		Description: "Set the daily step goal.",
		Body:        `{"userGoal":10000,"userGoalCategory":"manual"}, or {"userGoal":0,"userGoalCategory":"my-auto"} for the watch's automatic goal`,
	},
	{
		Name: "zones.set_heart_rate", Effect: EffectChange, Method: http.MethodPut, Path: "/biometric-service/heartRateZones/",
		Description: "Set heart rate zones.",
		Body:        `the whole list from fitness.heart_rate_zones, edited`,
	},
	{
		Name: "zones.set_power", Effect: EffectChange, Method: http.MethodPut, Path: "/biometric-service/powerZones/all",
		Description: "Set power zones and threshold power.",
		Body:        `the whole list from fitness.power_zones, edited`,
	},
	{
		Name: "profile.update_settings", Effect: EffectChange, Method: http.MethodPut, Path: "/userprofile-service/userprofile/user-settings/", CurrentValueEndpoint: "profile.settings",
		Description: "Change units, sleep times, height, weight or training days.",
		Body:        `the fields to change, such as {"userSleep":{"sleepTime":82800}} for 23:00 in seconds after midnight`,
	},
	{
		Name: "records.accept", Effect: EffectChange, IDField: "id", Method: http.MethodPut, Path: "/personalrecord-service/personalrecord/",
		Description: "Accept a personal record that is waiting.",
		Body:        `one entry from records.candidates, without its id`,
	},
	{
		Name: "records.discard", Effect: EffectErase, Method: http.MethodDelete, Path: "/personalrecord-service/personalrecordcandidate/v2/{candidate_id}",
		Description: "Discard a personal record that is waiting, for good.",
	},
	{
		Name: "records.erase", Effect: EffectErase, Method: http.MethodDelete, Path: "/personalrecord-service/personalrecord/v2/{record_id}",
		Description: "Delete a personal record for good.",
	},

	// Gear, courses and devices.
	{
		Name: "gear.create", Effect: EffectChange, IDField: "uuid", Method: http.MethodPost, Path: "/gear-service/gear/v2",
		Description: "Add shoes, a bike or other gear.",
		Body:        `{"uuid":null,"gearType":"SHOES","brand":"Brand","model":"Model","name":"Name","firstUseDate":"2026-01-31","maxUsageDate":null,"maxUsageDistanceMeters":800000,"maxUsageDurationSeconds":0,"usageType":"DISTANCE","notes":"Text","associatedActivityTypes":[]}`,
	},
	{
		Name: "gear.update", Effect: EffectChange, IDField: "uuid", Method: http.MethodPut, Path: "/gear-service/gear/v2/{gear_id}", CurrentValueEndpoint: "gear.get",
		Description: "Change gear.",
		Body:        `the fields to change, such as {"name":"Name","maxUsageDistanceMeters":700000}`,
	},
	{
		Name: "gear.set_status", Effect: EffectChange, Method: http.MethodPut, Path: "/gear-service/gear/v2/{gear_id}/status/{status}",
		Description: "Retire gear or bring it back. status is ACTIVE or RETIRED.",
	},
	{
		Name: "gear.link", Effect: EffectChange, Method: http.MethodPut, Path: "/gear-service/gear/link/{gear_id}/activity/{activity_id}",
		Description: "Record that an activity used a piece of gear.",
	},
	{
		Name: "gear.unlink", Effect: EffectChange, Method: http.MethodPut, Path: "/gear-service/gear/unlink/{gear_id}/activity/{activity_id}",
		Description: "Take a piece of gear off an activity.",
	},
	{
		Name: "gear.set_default", Effect: EffectChange, Method: http.MethodPut, Path: "/gear-service/gear/{gear_id}/activityType/{activity_type}/default/true",
		Description: "Use a piece of gear by default for an activity type, such as running.",
	},
	{
		Name: "gear.clear_default", Effect: EffectChange, Method: http.MethodDelete, Path: "/gear-service/gear/{gear_id}/activityType/{activity_type}",
		Description: "Stop using a piece of gear by default for an activity type.",
	},
	{
		Name: "gear.erase", Effect: EffectErase, Method: http.MethodDelete, Path: "/gear-service/gear/v2/{gear_id}",
		Description: "Delete gear and its history for good. gear.set_status retires it instead.",
	},
	{
		Name: "courses.create", Effect: EffectChange, IDField: "courseId", Method: http.MethodPost, Path: "/course-service/course",
		Description: "Save a course given in Garmin's own format.",
		Body:        `the shape courses.from_activity returns, with courseName and "rulePK":2 for private`,
	},
	{
		Name: "courses.favorite", Effect: EffectChange, Method: http.MethodPost, Path: "/course-service/course/favorites",
		Description: "Mark a course as a favourite.",
		Body:        `{"courseId":123}`,
	},
	{
		Name: "courses.unfavorite", Effect: EffectChange, Method: http.MethodDelete, Path: "/course-service/course/favorites/course/{course_id}",
		Description: "Take a course out of the favourites.",
	},
	{
		Name: "courses.erase", Effect: EffectErase, Method: http.MethodDelete, Path: "/course-service/course/{course_id}",
		Description: "Delete a course for good.",
	},
	{
		Name: "devices.set_primary_training", Effect: EffectChange, Method: http.MethodPut, Path: "/userprofile-service/userprofile/user-settings/primary-training-device",
		Description: "Choose the device training status and load come from.",
		Body:        `{"deviceId":123}`,
	},
	{
		Name: "devices.set_primary_wearable", Effect: EffectChange, Method: http.MethodPut, Path: "/device-service/deviceservice/device-info/{device_id}/primary-activity-tracker",
		Description: "Choose the device steps, stress and sleep come from.",
	},
}
