package connect

import "net/http"

// reads are the endpoints that change nothing.
var reads = []Endpoint{
	// Activities.
	{
		Name: "activities.list", Effect: EffectRead, Method: http.MethodGet, Path: "/activitylist-service/activities/search/activities",
		Query:       "start={offset=0}&limit={limit=20}&activityType={activity_type?}&startDate={start?}&endDate={end?}&search={search?}&minDistance={min_distance_m?}&maxDistance={max_distance_m?}&minDuration={min_duration_s?}&maxDuration={max_duration_s?}&minElevation={min_elevation_m?}&maxElevation={max_elevation_m?}&eventType={event_type?}&favorite={favorite?}&sortBy={sort_by?}&sortOrder={sort_order?}",
		Description: "Recorded activities, newest first, with filters. activity_type is a key such as running, cycling or strength_training. favorite=1 keeps favourites. sort_order is asc or desc.",
	},
	{
		Name: "activities.count", Effect: EffectRead, Method: http.MethodGet, Path: "/activitylist-service/activities/count",
		Description: "How many activities the account has.",
	},
	{
		Name: "activities.fastest_splits", Effect: EffectRead, Method: http.MethodGet, Path: "/activitylist-service/activities/fastest-splits",
		Query:       "numberOfBests={count=10}&startDate={start}&endDate={end}&activityType={activity_type=running}",
		Description: "The fastest splits at standard distances between two dates.",
	},
	{
		Name: "activities.favorites", Effect: EffectRead, Method: http.MethodGet, Path: "/activitylist-service/activities/favorite/{display_name}",
		Query:       "limit={limit=20}",
		Description: "Favourite activities.",
	},
	{
		Name: "activities.types", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/activityTypes",
		Description: "Every activity type with its typeId, typeKey and parentTypeId.",
	},
	{
		Name: "activities.event_types", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/eventTypes",
		Description: "Every event type an activity can have, such as race or training.",
	},
	{
		Name: "activities.totals", Effect: EffectRead, Method: http.MethodGet, Path: "/fitnessstats-service/activity",
		Query:       "startDate={start}&endDate={end}&aggregation={aggregation=lifetime}&groupByParentActivityType={group_by_type=true}&metric={metric=distance}",
		Description: "Totals between two dates. aggregation is lifetime, daily, weekly, monthly or yearly. metric is one name from activities.totals_metrics. Distance and elevation come back in centimetres, durations in milliseconds.",
	},
	{
		Name: "activities.totals_metrics", Effect: EffectRead, Method: http.MethodGet, Path: "/fitnessstats-service/activity/availableMetrics",
		Query:       "startDate={start}&endDate={end}&activityType={activity_type?}",
		Description: "Which metrics activities.totals can return.",
	},
	{
		Name: "activities.training_load", Effect: EffectRead, Method: http.MethodGet, Path: "/fitnessstats-service/activity/all",
		Query:       "startDate={start}&endDate={end}&metric=activityTrainingLoad&metric=duration&metric=distance",
		Description: "Training load, duration and distance of each activity between two dates.",
	},

	// One activity.
	{
		Name: "activity.get", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}",
		Description: "One activity's summary, metadata, type and event.",
	},
	{
		Name: "activity.series", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/details",
		Query:       "maxChartSize={points=2000}&maxPolylineSize={map_points=0}",
		Description: "The recorded series: heart rate, pace, power, cadence, elevation and so on, sampled down to a number of points.",
	},
	{
		Name: "activity.laps", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/laps",
		Description: "Laps.",
	},
	{
		Name: "activity.splits", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/splits",
		Description: "Splits, with pace, heart rate, power and running dynamics for each.",
	},
	{
		Name: "activity.typed_splits", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/typedsplits",
		Description: "Splits by kind, such as intervals, climbs, run and walk segments.",
	},
	{
		Name: "activity.split_summaries", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/split_summaries",
		Description: "Totals for each kind of split.",
	},
	{
		Name: "activity.heart_rate_zones", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/hrTimeInZones",
		Description: "Seconds in each heart rate zone.",
	},
	{
		Name: "activity.power_zones", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/powerTimeInZones",
		Description: "Seconds in each power zone.",
	},
	{
		Name: "activity.weather", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/weather",
		Description: "Weather at the start. Temperatures are in Fahrenheit.",
	},
	{
		Name: "activity.exercise_sets", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/exerciseSets",
		Description: "Sets, reps and weights of a strength activity. Weights are in grams.",
	},
	{
		Name: "activity.workouts", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/workouts",
		Description: "The structured workouts an activity followed.",
	},
	{
		Name: "activity.workout_steps", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/stepdetails",
		Description: "How each step of a structured workout went.",
	},
	{
		Name: "activity.gear", Effect: EffectRead, Method: http.MethodGet, Path: "/gear-service/activity/v2/{activity_id}",
		Description: "Gear used in an activity.",
	},
	{
		Name: "activity.records", Effect: EffectRead, Method: http.MethodGet, Path: "/personalrecord-service/personalrecord/prByActivityId/{activity_id}",
		Description: "Personal records an activity set.",
	},
	{
		Name: "activity.swim", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/swimDetails",
		Query:       "maxChartSize={points=2000}&maxPolylineSize={map_points=0}",
		Description: "Lengths and strokes of a pool swim.",
	},
	{
		Name: "activity.power_curve", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/powerCurve",
		Description: "Best power for each duration.",
	},
	{
		Name: "activity.track", Effect: EffectRead, Method: http.MethodGet, Path: "/activity-service/activity/{activity_id}/polyline/full-resolution",
		Description: "Every recorded point, as time, latitude and longitude.",
	},

	// Workouts and the training calendar.
	{
		Name: "workouts.list", Effect: EffectRead, Method: http.MethodGet, Path: "/workout-service/workouts",
		Query:       "start={offset=0}&limit={limit=50}&orderBy={order_by=UPDATE_DATE}&orderSeq={order=DESC}&sportTypeKey={sport?}&myWorkoutsOnly=true",
		Description: "Saved workouts.",
	},
	{
		Name: "workouts.get", Effect: EffectRead, Method: http.MethodGet, Path: "/workout-service/workout/{workout_id}",
		Description: "One saved workout with its steps.",
	},
	{
		Name: "workouts.types", Effect: EffectRead, Method: http.MethodGet, Path: "/workout-service/workout/types",
		Description: "The ids of workout sports, step types, end conditions and targets.",
	},
	{
		Name: "workouts.scheduled", Effect: EffectRead, Method: http.MethodGet, Path: "/workout-service/schedule/workoutScheduleByPeriod",
		Query:       "startDate={start}&endDate={end}",
		Description: "Workouts scheduled between two dates. The schedule id is what workouts.unschedule needs. Adaptive plan sessions are in calendar.month.",
	},
	{
		Name: "workouts.strength_benchmarks", Effect: EffectRead, Method: http.MethodGet, Path: "/workout-service/benchmarks",
		Description: "Saved one-rep maximums.",
	},
	{
		Name: "plans.list", Effect: EffectRead, Method: http.MethodGet, Path: "/trainingplan-service/trainingplan/plans",
		Query:       "limit={limit=20}&status={status?}",
		Description: "Training plans on the account.",
	},
	{
		Name: "plans.get", Effect: EffectRead, Method: http.MethodGet, Path: "/trainingplan-service/trainingplan/phased/{plan_id}",
		Description: "One training plan with fixed phases.",
	},
	{
		Name: "plans.get_adaptive", Effect: EffectRead, Method: http.MethodGet, Path: "/trainingplan-service/trainingplan/fbt-adaptive/{plan_id}",
		Description: "One adaptive training plan, such as a Garmin Run Coach plan.",
	},
	{
		Name: "plans.tasks", Effect: EffectRead, Method: http.MethodGet, Path: "/trainingplan-service/trainingplan/tasks/{plan_id}",
		Query:       "localeKey=en",
		Description: "The workouts of a training plan.",
	},
	{
		Name: "calendar.month", Effect: EffectRead, Method: http.MethodGet, Path: "/calendar-service/year/{year}/month/{month_from_zero}",
		Description: "Everything on one month's calendar: activities, scheduled workouts, plan sessions, races, notes and weigh-ins. Months count from zero, so January is 0 and December is 11.",
	},
	{
		Name: "calendar.year", Effect: EffectRead, Method: http.MethodGet, Path: "/calendar-service/year/{year}",
		Description: "Which days of a year have something on them.",
	},
	{
		Name: "calendar.events", Effect: EffectRead, Method: http.MethodGet, Path: "/calendar-service/events",
		Query:       "startDate={start}&endDate={end}",
		Description: "Races and goal events between two dates.",
	},
	{
		Name: "calendar.upcoming", Effect: EffectRead, Method: http.MethodGet, Path: "/calendar-service/events/upcoming",
		Query:       "numDaysForward={days=180}&limit={limit=20}",
		Description: "Races and goal events coming up.",
	},
	{
		Name: "calendar.event", Effect: EffectRead, Method: http.MethodGet, Path: "/calendar-service/event/{event_id}",
		Description: "One race or goal event in full.",
	},
	{
		Name: "calendar.primary_event", Effect: EffectRead, Method: http.MethodGet, Path: "/calendar-service/event/primary",
		Description: "The main race training is aimed at.",
	},

	// Sleep and recovery.
	{
		Name: "sleep.day", Effect: EffectRead, Method: http.MethodGet, Path: "/sleep-service/sleep/dailySleepData",
		Query:       "date={date}",
		Description: "One night: stages, scores, naps, breathing, body battery change and overnight HRV.",
	},
	{
		Name: "sleep.range", Effect: EffectRead, Method: http.MethodGet, Path: "/sleep-service/stats/sleep/daily/{start}/{end}",
		Description: "Sleep for each day, at most 28 days.",
	},
	{
		Name: "sleep.weekly", Effect: EffectRead, Method: http.MethodGet, Path: "/sleep-service/stats/sleep/weekly/{end}/{weeks=12}",
		Description: "Average sleep for each week up to a date.",
	},
	{
		Name: "sleep.scores", Effect: EffectRead, Method: http.MethodGet, Path: "/sleep-service/stats/daily/sleep/score/{start}/{end}",
		Description: "Sleep scores for each day, at most 85 days.",
	},
	{
		Name: "sleep.naps", Effect: EffectRead, Method: http.MethodGet, Path: "/sleep-service/sleep/naps/{date}",
		Query:       "includeOverlaps=true",
		Description: "Naps on one day.",
	},
	{
		Name: "hrv.day", Effect: EffectRead, Method: http.MethodGet, Path: "/hrv-service/hrv/{date}",
		Description: "One night's HRV with its readings, status and baseline.",
	},
	{
		Name: "hrv.range", Effect: EffectRead, Method: http.MethodGet, Path: "/hrv-service/hrv/daily/{start}/{end}",
		Description: "HRV status and averages for each night.",
	},
	{
		Name: "body_battery.range", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/bodyBattery/reports/daily",
		Query:       "startDate={start}&endDate={end}",
		Description: "Body battery charged, drained and its curve, for each day.",
	},
	{
		Name: "body_battery.events", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/bodyBattery/events/{date}",
		Description: "What charged and drained body battery on one day.",
	},
	{
		Name: "stress.day", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/dailyStress/{date}",
		Description: "One day's stress and body battery readings.",
	},
	{
		Name: "stress.range", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/stress/daily/{start}/{end}",
		Description: "Average stress for each day, at most 28 days.",
	},
	{
		Name: "readiness.day", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/trainingreadiness/{date}",
		Description: "Training readiness and the factors behind it.",
	},
	{
		Name: "readiness.range", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/trainingreadiness/{start}/{end}",
		Description: "Training readiness between two dates. A day can have several entries.",
	},
	{
		Name: "health_status.day", Effect: EffectRead, Method: http.MethodGet, Path: "/healthstatus-service/healthstatus/summary/{date}",
		Description: "Health Status: whether overnight heart rate, HRV, breathing, skin temperature and blood oxygen are in the usual range.",
	},
	{
		Name: "health_status.range", Effect: EffectRead, Method: http.MethodGet, Path: "/healthstatus-service/healthstatus/summary/{start}/{end}",
		Description: "Health Status for each day.",
	},

	// Daily health.
	{
		Name: "day.summary", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/usersummary/daily/{display_name}",
		Query:       "calendarDate={date}",
		Description: "One day's totals: steps, distance, calories, floors, heart rate, stress, body battery and intensity minutes.",
	},
	{
		Name: "day.summaries", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/v2/dailysummaries",
		Query:       "startDate={start}&endDate={end}",
		Description: "day.summary for each day between two dates.",
	},
	{
		Name: "day.events", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/dailyEvents",
		Query:       "calendarDate={date}",
		Description: "Movement Garmin detected without a recording.",
	},
	{
		Name: "steps.day", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/dailySummaryChart/{display_name}",
		Query:       "date={date}",
		Description: "Steps for each 15 minutes of a day.",
	},
	{
		Name: "steps.range", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/steps/daily/{start}/{end}",
		Description: "Steps and goal for each day, at most 28 days.",
	},
	{
		Name: "steps.weekly", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/steps/weekly/{end}/{weeks=12}",
		Description: "Average steps for each week.",
	},
	{
		Name: "steps.goal", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/wellness-goals/consolidated/steps/{date}",
		Description: "The step goal.",
	},
	{
		Name: "heart_rate.day", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/dailyHeartRate/{display_name}",
		Query:       "date={date}",
		Description: "One day's heart rate readings with resting, lowest and highest.",
	},
	{
		Name: "heart_rate.range", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/heartRate/daily/{start}/{end}",
		Description: "Resting, lowest and highest heart rate for each day, at most 28 days.",
	},
	{
		Name: "intensity_minutes.day", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/daily/im/{date}",
		Description: "Intensity minutes on one day and in its week.",
	},
	{
		Name: "intensity_minutes.weekly", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/im/weekly/{start}/{end}",
		Description: "Intensity minutes for each week.",
	},
	{
		Name: "breathing.day", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/daily/respiration/{date}",
		Description: "Breathing rate through one day.",
	},
	{
		Name: "blood_oxygen.day", Effect: EffectRead, Method: http.MethodGet, Path: "/wellness-service/wellness/daily/spo2acclimation/{date}",
		Description: "Blood oxygen and altitude acclimation on one day.",
	},
	{
		Name: "floors.range", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/floors/daily/{start}/{end}",
		Description: "Floors climbed for each day, at most 28 days.",
	},
	{
		Name: "calories.range", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/daily/{start}/{end}",
		Query:       "statsType=CALORIES&currentDate={end}",
		Description: "Active, resting and total calories for each day, at most 28 days.",
	},
	{
		Name: "hydration.day", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/usersummary/hydration/allData/{date}",
		Description: "Drinks, goal and sweat loss on one day.",
	},
	{
		Name: "lifestyle.day", Effect: EffectRead, Method: http.MethodGet, Path: "/lifestylelogging-service/dailyLog/{date}",
		Description: "Lifestyle logging on one day, such as alcohol or caffeine.",
	},
	{
		Name: "lifestyle.behaviours", Effect: EffectRead, Method: http.MethodGet, Path: "/lifestylelogging-service/behaviours/{date}",
		Description: "The behaviours lifestyle logging can track, with their ids.",
	},
	{
		Name: "jet_lag.day", Effect: EffectRead, Method: http.MethodGet, Path: "/jetlag-service/jetlag/status/daily/{date}",
		Description: "Jet lag advice for one day of a trip.",
	},
	{
		Name: "health_snapshots.range", Effect: EffectRead, Method: http.MethodGet, Path: "/wellnessactivity-service/activity/summary/range/{start}/{end}",
		Description: "Health Snapshot recordings.",
	},

	// Body.
	{
		Name: "weight.range", Effect: EffectRead, Method: http.MethodGet, Path: "/weight-service/weight/dateRange",
		Query:       "startDate={start}&endDate={end}",
		Description: "Weight and body composition. Weights are in grams.",
	},
	{
		Name: "weight.weigh_ins", Effect: EffectRead, Method: http.MethodGet, Path: "/weight-service/weight/range/{start}/{end}",
		Query:       "includeAll=true",
		Description: "Every weigh-in, with the samplePk weight.erase needs.",
	},
	{
		Name: "weight.latest", Effect: EffectRead, Method: http.MethodGet, Path: "/weight-service/weight/latest",
		Query:       "date={date}&ignorePriority=true",
		Description: "The latest weigh-in up to a date.",
	},
	{
		Name: "blood_pressure.range", Effect: EffectRead, Method: http.MethodGet, Path: "/bloodpressure-service/bloodpressure/range/{start}/{end}",
		Query:       "includeAll=true",
		Description: "Blood pressure readings, with the version blood_pressure.erase needs.",
	},

	// Fitness.
	{
		Name: "fitness.training_status", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/trainingstatus/aggregated/{date}",
		Description: "Training status, load balance and VO2 max on one day.",
	},
	{
		Name: "fitness.training_status_weekly", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/trainingstatus/weekly/{display_name}",
		Query:       "fromCalendarDate={start}&toCalendarDate={end}",
		Description: "Training status and load for each week.",
	},
	{
		Name: "fitness.load_balance", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/trainingloadbalance/latest/{date}",
		Description: "Four-week load split into low aerobic, high aerobic and anaerobic.",
	},
	{
		Name: "fitness.vo2_max", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/maxmet/{aggregation=daily}/{start}/{end}",
		Query:       "sport={sport?}",
		Description: "VO2 max over time. aggregation is daily, weekly or monthly.",
	},
	{
		Name: "fitness.vo2_max_latest", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/maxmet/latest/{date}",
		Description: "The latest VO2 max for running and cycling.",
	},
	{
		Name: "fitness.race_predictions", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/racepredictions/latest/{display_name}",
		Description: "Predicted 5 km, 10 km, half marathon and marathon times, in seconds.",
	},
	{
		Name: "fitness.race_predictions_range", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/racepredictions/{aggregation=daily}/{display_name}",
		Query:       "fromCalendarDate={start}&toCalendarDate={end}",
		Description: "Race predictions over time. aggregation is daily or monthly, over at most a year.",
	},
	{
		Name: "fitness.endurance_score", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/endurancescore/stats",
		Query:       "startDate={start}&endDate={end}&aggregation={aggregation=weekly}",
		Description: "Endurance score over time.",
	},
	{
		Name: "fitness.hill_score", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/hillscore/stats",
		Query:       "startDate={start}&endDate={end}&aggregation={aggregation=daily}",
		Description: "Hill score over time.",
	},
	{
		Name: "fitness.running_tolerance", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/runningtolerance/stats",
		Query:       "startDate={start}&endDate={end}&aggregation={aggregation=weekly}",
		Description: "Running tolerance: how much running load the body is ready for.",
	},
	{
		Name: "fitness.running_economy", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/runningeconomy/latest/{date}",
		Description: "Running economy. Needs a heart rate strap that measures step speed loss.",
	},
	{
		Name: "fitness.cycling_ability", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/cycling-ability/latest",
		Query:       "calendarDate={date}",
		Description: "Cycling ability: aerobic endurance, aerobic capacity and anaerobic capacity.",
	},
	{
		Name: "fitness.heat_altitude", Effect: EffectRead, Method: http.MethodGet, Path: "/metrics-service/metrics/heataltitudeacclimation/latest/{date}",
		Description: "Heat and altitude acclimation.",
	},
	{
		Name: "fitness.fitness_age", Effect: EffectRead, Method: http.MethodGet, Path: "/fitnessage-service/fitnessage/v2/{date}",
		Description: "Fitness age, what drives it and how low it could go.",
	},
	{
		Name: "fitness.lactate_threshold", Effect: EffectRead, Method: http.MethodGet, Path: "/biometric-service/biometric/latestLactateThreshold",
		Description: "Lactate threshold pace and heart rate.",
	},
	{
		Name: "fitness.cycling_ftp", Effect: EffectRead, Method: http.MethodGet, Path: "/biometric-service/biometric/latestFunctionalThresholdPower/CYCLING",
		Description: "Cycling FTP.",
	},
	{
		Name: "fitness.ftp_range", Effect: EffectRead, Method: http.MethodGet, Path: "/biometric-service/stats/functionalThresholdPower/range/{start}/{end}",
		Query:       "sport={sport=RUNNING}&aggregation={aggregation=daily}&aggregationStrategy=LATEST",
		Description: "Threshold power over time. sport is RUNNING or CYCLING.",
	},
	{
		Name: "fitness.power_curve", Effect: EffectRead, Method: http.MethodGet, Path: "/fitnessstats-service/powerCurve",
		Query:       "startDate={start}&endDate={end}&sport={sport=cycling}",
		Description: "Best power for each duration between two dates.",
	},
	{
		Name: "fitness.heart_rate_zones", Effect: EffectRead, Method: http.MethodGet, Path: "/biometric-service/heartRateZones/v2",
		Query:       "generateDefaults=false",
		Description: "Heart rate zones for each sport. zones.set_heart_rate takes this list back, edited.",
	},
	{
		Name: "fitness.power_zones", Effect: EffectRead, Method: http.MethodGet, Path: "/biometric-service/powerZones/sports/all",
		Description: "Power zones for each sport. zones.set_power takes this list back, edited.",
	},
	{
		Name: "fitness.current", Effect: EffectRead, Method: http.MethodGet, Path: "/userprofile-service/biometric/current/{display_name}",
		Description: "Current height, weight, VO2 max, threshold and FTP.",
	},
	{
		Name: "records.list", Effect: EffectRead, Method: http.MethodGet, Path: "/personalrecord-service/personalrecord/prs/{display_name}",
		Query:       "includeHistory={include_history=false}",
		Description: "Personal records.",
	},
	{
		Name: "records.types", Effect: EffectRead, Method: http.MethodGet, Path: "/personalrecord-service/personalrecordtype/prtypes/{display_name}",
		Description: "What each personal record typeId means.",
	},
	{
		Name: "records.candidates", Effect: EffectRead, Method: http.MethodGet, Path: "/personalrecord-service/personalrecordcandidate/{display_name}",
		Description: "Personal records waiting to be accepted.",
	},
	{
		Name: "totals.lifetime", Effect: EffectRead, Method: http.MethodGet, Path: "/usersummary-service/stats/connectLifetimeTotals/{display_name}",
		Description: "Lifetime totals.",
	},
	{
		Name: "goals.list", Effect: EffectRead, Method: http.MethodGet, Path: "/goal-service/goal/goals",
		Query:       "status={status=active}&start={offset=1}&limit={limit=30}&sortOrder=asc",
		Description: "Activity goals. status is active, future or past.",
	},
	{
		Name: "goals.daily", Effect: EffectRead, Method: http.MethodGet, Path: "/goal-service/goal/user/effective/{date}",
		Description: "Goals for intensity minutes, floors and drinks.",
	},
	{
		Name: "badges.earned", Effect: EffectRead, Method: http.MethodGet, Path: "/badge-service/badge/earned",
		Description: "Badges earned.",
	},
	{
		Name: "badges.available", Effect: EffectRead, Method: http.MethodGet, Path: "/badge-service/badge/available",
		Description: "Badges still to earn.",
	},

	// Gear, courses and devices.
	{
		Name: "gear.list", Effect: EffectRead, Method: http.MethodGet, Path: "/gear-service/gear/v2/list",
		Query:       "start={offset=0}&limit={limit=100}&gearStatuses={status?}",
		Description: "Shoes, bikes and other gear. status is ACTIVE or RETIRED.",
	},
	{
		Name: "gear.get", Effect: EffectRead, Method: http.MethodGet, Path: "/gear-service/gear/v2/{gear_id}",
		Description: "One piece of gear in full. gear.update takes this object back, edited.",
	},
	{
		Name: "gear.stats", Effect: EffectRead, Method: http.MethodGet, Path: "/gear-service/gear/stats/{gear_id}",
		Description: "Distance and number of activities for one piece of gear.",
	},
	{
		Name: "gear.activities", Effect: EffectRead, Method: http.MethodGet, Path: "/activitylist-service/activities/{gear_id}/gear",
		Query:       "start={offset=0}&limit={limit=20}",
		Description: "Activities one piece of gear was used in.",
	},
	{
		Name: "gear.types", Effect: EffectRead, Method: http.MethodGet, Path: "/gear-service/gear/v2/user-gear-types",
		Description: "The kinds of gear.",
	},
	{
		Name: "courses.list", Effect: EffectRead, Method: http.MethodGet, Path: "/course-service/course/owner/{display_name}",
		Description: "Saved courses.",
	},
	{
		Name: "courses.get", Effect: EffectRead, Method: http.MethodGet, Path: "/course-service/course/{course_id}",
		Description: "One course with every point.",
	},
	{
		Name: "courses.metadata", Effect: EffectRead, Method: http.MethodGet, Path: "/course-service/course/metadata/{course_id}",
		Description: "One course's name, sport, distance and privacy.",
	},
	{
		Name: "courses.climbs", Effect: EffectRead, Method: http.MethodGet, Path: "/course-service/course/climbs/onroute/{course_id}",
		Description: "The climbs on a course.",
	},
	{
		Name: "courses.pace_plans", Effect: EffectRead, Method: http.MethodGet, Path: "/course-service/pacebands",
		Description: "PacePro pace plans.",
	},
	{
		Name: "courses.from_activity", Effect: EffectRead, Method: http.MethodGet, Path: "/course-service/course/convert/activity/{activity_id}",
		Description: "An activity's track as an unsaved course, which courses.create takes.",
	},
	{
		Name: "devices.list", Effect: EffectRead, Method: http.MethodGet, Path: "/device-service/deviceregistration/devices",
		Description: "Registered devices with everything Garmin knows about them.",
	},
	{
		Name: "devices.last_used", Effect: EffectRead, Method: http.MethodGet, Path: "/device-service/deviceservice/mylastused",
		Description: "The device that synced last, and when.",
	},
	{
		Name: "devices.primary", Effect: EffectRead, Method: http.MethodGet, Path: "/web-gateway/device-info/primary-training-device",
		Description: "Which devices are the primary training device and primary wearable.",
	},
	{
		Name: "devices.pending", Effect: EffectRead, Method: http.MethodGet, Path: "/device-service/devicemessage/messages",
		Description: "What is waiting to sync to the devices.",
	},
	{
		Name: "devices.solar", Effect: EffectRead, Method: http.MethodGet, Path: "/device-service/devicemonitoring/solargain/{device_id}/{start}/{end}",
		Description: "Solar charging for each day.",
	},
	{
		Name: "devices.sensors", Effect: EffectRead, Method: http.MethodGet, Path: "/device-service/sensors",
		Description: "Paired sensors.",
	},
	{
		Name: "profile.settings", Effect: EffectRead, Method: http.MethodGet, Path: "/userprofile-service/userprofile/user-settings",
		Description: "Units, sleep times, birth date, sex, height, weight and training days.",
	},

	// Food.
	{
		Name: "food.day", Effect: EffectRead, Method: http.MethodGet, Path: "/nutrition-service/food/logs/{date}",
		Query:       "includeGoals=true&includeNutrition=true",
		Description: "Food logged on one day, with goals.",
	},
	{
		Name: "food.calories", Effect: EffectRead, Method: http.MethodGet, Path: "/nutrition-service/calorie/summary/daily",
		Query:       "startDate={start}&endDate={end}&currentDate={end}&isDataForReport=true",
		Description: "Calories eaten for each meal and day.",
	},
}
