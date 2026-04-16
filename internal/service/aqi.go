// Package service contains business logic for all EnvDash endpoints.
package service

// aqiBreakpoint maps a pollutant concentration range to an AQI range.
type aqiBreakpoint struct {
	cLow  float64 // lower concentration bound
	cHigh float64 // upper concentration bound
	iLow  float64 // lower AQI bound
	iHigh float64 // upper AQI bound
}

// Breakpoints for PM2.5
var pm25Breakpoints = []aqiBreakpoint{
	{0.0, 12.0, 0, 50},
	{12.1, 35.4, 51, 100},
	{35.5, 55.4, 101, 150},
	{55.5, 150.4, 151, 200},
	{150.5, 250.4, 201, 300},
	{250.5, 350.4, 301, 400},
	{350.5, 500.4, 401, 500},
}

// Breakpoints for PM10
var pm10Breakpoints = []aqiBreakpoint{
	{0, 54, 0, 50},
	{55, 154, 51, 100},
	{155, 254, 101, 150},
	{255, 354, 151, 200},
	{355, 424, 201, 300},
	{425, 504, 301, 400},
	{505, 604, 401, 500},
}

// aqiLevels maps AQI upper bounds
var aqiLevels = []struct {
	max   float64
	label string
}{
	{50, "Good"},
	{100, "Moderate"},
	{150, "Unhealthy for Sensitive Groups"},
	{200, "Unhealthy"},
	{300, "Very Unhealthy"},
	{500, "Hazardous"},
}

// calcAQI converts a pollution level into an AQI number using EPA rules.
// It finds where the value fits in a table and calculates the AQI from that.
// If the value is higher than the table allows, it returns 500.
func calcAQI(concentration float64, breakpoints []aqiBreakpoint) float64 {
	for _, bp := range breakpoints {
		if concentration >= bp.cLow && concentration <= bp.cHigh {
			return ((bp.iHigh-bp.iLow)/(bp.cHigh-bp.cLow))*(concentration-bp.cLow) + bp.iLow
		}
	}
	if concentration > pm25Breakpoints[len(pm25Breakpoints)-1].cHigh {
		return 500
	}
	return 0
}

// AQILevel returns the EPA category label for a computed AQI value.
func AQILevel(aqi float64) string {
	for _, l := range aqiLevels {
		if aqi <= l.max {
			return l.label
		}
	}
	return "Hazardous"
}

// AQIFromPM25 returns the AQI for a PM2.5 concentration in micrograms per
// cubicmeter
func AQIFromPM25(pm25 float64) float64 {
	return calcAQI(pm25, pm25Breakpoints)
}

// AQIFromPM10 returns the AQI for a PM10 concentration in micrograms per
// cubicmeter.
func AQIFromPM10(pm10 float64) float64 {
	return calcAQI(pm10, pm10Breakpoints)
}

// DominantAQILevel returns the EPA level for the dominant (higher) AQI
// between PM2.5 and PM10.
func DominantAQILevel(pm25, pm10 float64) string {
	aqi25 := AQIFromPM25(pm25)
	aqi10 := AQIFromPM10(pm10)
	dominant := aqi25
	if aqi10 > dominant {
		dominant = aqi10
	}
	return AQILevel(dominant)
}
