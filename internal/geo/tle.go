package geo

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// Two-line element propagation.
//
// This is an analytic J2 secular model, not the full SGP4/SDP4 chain. It keeps
// every term that matters for a situational display (nodal precession, argument
// of perigee drift, mean-motion correction) and drops the short-period terms
// that only matter for conjunction analysis. Expect kilometre-level drift over
// a day; do not use it for close-approach screening.

const (
	muKM3S2       = 398600.4418
	earthRadiusKM = 6378.137
	j2            = 1.08262668e-3
)

// TLE is a parsed element set. All angles are degrees, mean motion is rev/day.
type TLE struct {
	Name         string
	Line1        string
	Line2        string
	NoradID      int
	Epoch        time.Time
	Inclination  float64
	RAAN         float64
	Eccentricity float64
	ArgPerigee   float64
	MeanAnomaly  float64
	MeanMotion   float64
	BStar        float64
}

// ParseTLEs reads a CelesTrak-style stream of name + two element lines. It is
// tolerant of blank lines and comment headers and skips malformed records
// rather than aborting the whole feed.
func ParseTLEs(text string) []TLE {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	sets := make([]TLE, 0, 64)

	for index := 0; index+2 < len(lines); {
		name := strings.TrimSpace(lines[index])
		line1 := lines[index+1]
		line2 := lines[index+2]

		if !strings.HasPrefix(strings.TrimSpace(line1), "1 ") || !strings.HasPrefix(strings.TrimSpace(line2), "2 ") {
			index++
			continue
		}

		parsed, err := ParseTLE(name, line1, line2)
		if err != nil {
			index += 3
			continue
		}
		sets = append(sets, parsed)
		index += 3
	}
	return sets
}

// ParseTLE parses one element set.
func ParseTLE(name, line1, line2 string) (TLE, error) {
	if len(line1) < 61 || len(line2) < 63 {
		return TLE{}, fmt.Errorf("TLE line too short")
	}

	satnum, err := strconv.Atoi(strings.TrimSpace(field(line1, 2, 7)))
	if err != nil {
		return TLE{}, fmt.Errorf("NORAD id: %w", err)
	}

	year2, err := strconv.Atoi(strings.TrimSpace(field(line1, 18, 20)))
	if err != nil {
		return TLE{}, fmt.Errorf("epoch year: %w", err)
	}
	dayOfYear, err := strconv.ParseFloat(strings.TrimSpace(field(line1, 20, 32)), 64)
	if err != nil {
		return TLE{}, fmt.Errorf("epoch day: %w", err)
	}

	year := 2000 + year2
	if year2 >= 57 {
		year = 1900 + year2
	}
	epoch := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).
		Add(time.Duration((dayOfYear - 1) * 24 * float64(time.Hour)))

	inclination, err := parseAngle(line2, 8, 16)
	if err != nil {
		return TLE{}, fmt.Errorf("inclination: %w", err)
	}
	raan, err := parseAngle(line2, 17, 25)
	if err != nil {
		return TLE{}, fmt.Errorf("raan: %w", err)
	}
	eccentricity, err := strconv.ParseFloat("0."+strings.TrimSpace(field(line2, 26, 33)), 64)
	if err != nil {
		return TLE{}, fmt.Errorf("eccentricity: %w", err)
	}
	argPerigee, err := parseAngle(line2, 34, 42)
	if err != nil {
		return TLE{}, fmt.Errorf("arg perigee: %w", err)
	}
	meanAnomaly, err := parseAngle(line2, 43, 51)
	if err != nil {
		return TLE{}, fmt.Errorf("mean anomaly: %w", err)
	}
	meanMotion, err := strconv.ParseFloat(strings.TrimSpace(field(line2, 52, 63)), 64)
	if err != nil {
		return TLE{}, fmt.Errorf("mean motion: %w", err)
	}
	bstar, _ := parseImplied(field(line1, 53, 61))

	return TLE{
		Name:         strings.TrimSpace(name),
		Line1:        strings.TrimSpace(line1),
		Line2:        strings.TrimSpace(line2),
		NoradID:      satnum,
		Epoch:        epoch,
		Inclination:  inclination,
		RAAN:         raan,
		Eccentricity: eccentricity,
		ArgPerigee:   argPerigee,
		MeanAnomaly:  meanAnomaly,
		MeanMotion:   meanMotion,
		BStar:        bstar,
	}, nil
}

func field(line string, start, end int) string {
	if start < 0 || start >= len(line) {
		return ""
	}
	if end > len(line) {
		end = len(line)
	}
	return line[start:end]
}

func parseAngle(line string, start, end int) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(field(line, start, end)), 64)
}

// parseImplied handles TLE's implied-decimal notation: " 13096-3" is
// 0.13096e-3, "-11606-4" is -0.11606e-4.
func parseImplied(raw string) (float64, bool) {
	value := strings.TrimSpace(raw)
	if value == "" || value == "00000+0" || value == "00000-0" {
		return 0, true
	}

	sign := 1.0
	if value[0] == '-' {
		sign = -1
		value = value[1:]
	} else if value[0] == '+' {
		value = value[1:]
	}

	exponentIndex := -1
	for index := 1; index < len(value); index++ {
		if value[index] == '+' || value[index] == '-' {
			exponentIndex = index
			break
		}
	}
	if exponentIndex < 0 {
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0, false
		}
		return sign * parsed, true
	}

	mantissa, err := strconv.ParseFloat("0."+value[:exponentIndex], 64)
	if err != nil {
		return 0, false
	}
	exponent, err := strconv.Atoi(value[exponentIndex:])
	if err != nil {
		return 0, false
	}
	return sign * mantissa * math.Pow(10, float64(exponent)), true
}

// SubPoint is the satellite's current ground position and altitude.
type SubPoint struct {
	Position model.LatLon
	Altitude float64 // km above mean Earth radius
	Radius   float64 // km from Earth centre
}

// Propagate computes the sub-satellite point at a given time.
func (t TLE) Propagate(at time.Time) (SubPoint, bool) {
	if t.MeanMotion <= 0 {
		return SubPoint{}, false
	}

	n0 := t.MeanMotion * 2 * math.Pi / 86400 // rad/s
	a := math.Cbrt(muKM3S2 / (n0 * n0))
	ecc := t.Eccentricity
	if ecc < 0 || ecc >= 1 {
		return SubPoint{}, false
	}

	inclination := t.Inclination * DegToRad
	p := a * (1 - ecc*ecc)
	meanMotionCorrection := 1.5 * j2 * math.Pow(earthRadiusKM/p, 2) * n0

	raanDot := -meanMotionCorrection * math.Cos(inclination)
	argPerigeeDot := meanMotionCorrection * (2 - 2.5*math.Sin(inclination)*math.Sin(inclination))
	meanAnomalyDot := n0 * (1 + 0.75*j2*math.Pow(earthRadiusKM/p, 2)*
		math.Sqrt(1-ecc*ecc)*(3*math.Cos(inclination)*math.Cos(inclination)-1))

	dt := at.Sub(t.Epoch).Seconds()

	raan := (t.RAAN * DegToRad) + raanDot*dt
	argPerigee := (t.ArgPerigee * DegToRad) + argPerigeeDot*dt
	meanAnomaly := math.Mod((t.MeanAnomaly*DegToRad)+meanAnomalyDot*dt, 2*math.Pi)
	if meanAnomaly < 0 {
		meanAnomaly += 2 * math.Pi
	}

	eccentricAnomaly := meanAnomaly
	for iteration := 0; iteration < 10; iteration++ {
		f := eccentricAnomaly - ecc*math.Sin(eccentricAnomaly) - meanAnomaly
		fPrime := 1 - ecc*math.Cos(eccentricAnomaly)
		delta := f / fPrime
		eccentricAnomaly -= delta
		if math.Abs(delta) < 1e-10 {
			break
		}
	}

	radius := a * (1 - ecc*math.Cos(eccentricAnomaly))
	trueAnomaly := 2 * math.Atan2(
		math.Sqrt(1+ecc)*math.Sin(eccentricAnomaly/2),
		math.Sqrt(1-ecc)*math.Cos(eccentricAnomaly/2),
	)
	argumentOfLatitude := argPerigee + trueAnomaly

	xOrbital := radius * math.Cos(argumentOfLatitude)
	yOrbital := radius * math.Sin(argumentOfLatitude)

	x := xOrbital*math.Cos(raan) - yOrbital*math.Cos(inclination)*math.Sin(raan)
	y := xOrbital*math.Sin(raan) + yOrbital*math.Cos(inclination)*math.Cos(raan)
	z := yOrbital * math.Sin(inclination)

	latitude := math.Asin(Clamp(z/radius, -1, 1)) * RadToDeg
	longitude := NormalizeLon(math.Atan2(y, x)*RadToDeg - GMSTDegrees(at))

	altitude := radius - earthRadiusKM
	if altitude < 80 || math.IsNaN(latitude) || math.IsNaN(longitude) {
		return SubPoint{}, false
	}

	return SubPoint{
		Position: model.LatLon{Lat: latitude, Lon: longitude},
		Altitude: altitude,
		Radius:   radius,
	}, true
}

// GMSTDegrees is Greenwich mean sidereal time (IAU 1982, truncated). One
// arcminute of error here is 1.8 km at the equator, well inside the display's
// resolution.
func GMSTDegrees(at time.Time) float64 {
	seconds := float64(at.Unix()) + float64(at.Nanosecond())/1e9
	jd := seconds/86400 + 2440587.5
	days := jd - 2451545.0
	centuries := days / 36525
	gmst := 280.46061837 + 360.98564736629*days +
		0.000387933*centuries*centuries -
		centuries*centuries*centuries/38710000
	return math.Mod(gmst, 360)
}

// GroundTrack samples the next minutes of a satellite's path for the selected
// target trail. stepSeconds controls resolution.
func (t TLE) GroundTrack(from time.Time, minutes int, stepSeconds int) []model.LatLon {
	if stepSeconds <= 0 {
		stepSeconds = 30
	}
	points := make([]model.LatLon, 0, minutes*60/stepSeconds+1)
	for offset := 0; offset <= minutes*60; offset += stepSeconds {
		sub, ok := t.Propagate(from.Add(time.Duration(offset) * time.Second))
		if !ok {
			continue
		}
		points = append(points, sub.Position)
	}
	return points
}
