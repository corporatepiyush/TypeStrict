package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	earthRadius = 3440.0
	pi          = 3.141592653589793
	twoPi       = pi * 2.0
)

func toRadians(deg float64) float64 { return (deg * pi) / 180.0 }
func toDegrees(rad float64) float64 { return (rad * 180.0) / pi }
func fmod360(deg float64) float64   { return deg - math.Floor(deg/360.0)*360.0 }

var (
	latRe          = regexp.MustCompile(`^(?P<hem>[NSns-])?(?P<deg>\d{1,2})(?: (?P<min>[0-5]?\d\.\d{0,3})'?|(?P<frac>\.\d{0,6}))?$`)
	lonRe          = regexp.MustCompile(`^(?P<hem>[EWew-])?(?P<deg>\d{1,3})(?: (?P<min>[0-5]?\d\.\d{0,3})|(?P<frac>\.\d{0,6}))?$`)
	timeRe         = regexp.MustCompile(`^(?P<p1>\d{1,2})(?::(?P<p2>\d{2}))?(?::(?P<p3>\d{2}))?$`)
	windModRe      = regexp.MustCompile(`^(?P<dir>\d{1,3})@(?P<spd>\d{1,3})$`)
	tasModRe       = regexp.MustCompile(`^(?P<tas>\d{1,3})KTS$`)
	rallyWithFixRe = regexp.MustCompile(`^(?P<fix>[0-9A-Z.]{3,16})\|(?P<kind>START|TIMING)$`)
	taxiRe         = regexp.MustCompile(`^TAXI(?:\|(?P<t>[0-9:]+))?$`)
	runupRe        = regexp.MustCompile(`^RUNUP(?:\|(?P<t>[0-9:]+))?$`)
	takeoffRe      = regexp.MustCompile(`^TAKEOFF(?:\|(?P<t>[0-9:]+))?(?:\|(?P<brg>\d{1,3})@(?P<dist>\d{1,2}(?:\.\d{1,4})?))?$`)
	climbRe        = regexp.MustCompile(`^CLIMB\|(?P<alt>\d{3,5})\|(?P<t>[0-9:]+)$`)
	patternRe      = regexp.MustCompile(`^PATTERN\|(?P<t>[0-9:]+)$`)
	turnRe         = regexp.MustCompile(`^(?P<dir>LEFT|RIGHT)(?:\|\+(?P<extra>\d))?$`)
)

func parseUint(s string) int {
	v := 0
	for i := 0; i < len(s); i++ {
		v = v*10 + int(s[i]-'0')
	}
	return v
}

func parseFloat(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	return v
}

func decimalLatitude(s string) float64 {
	m := latRe.FindStringSubmatchIndex(s)
	if m == nil {
		return 0.0
	}
	sign := 1.0
	if m[2] >= 0 && m[3] > m[2] {
		c := s[m[2]]
		if c == 'S' || c == 's' || c == '-' {
			sign = -1.0
		}
	}
	deg := parseUint(s[m[4]:m[5]])
	extra := 0.0
	if deg != 90 {
		if m[6] >= 0 {
			extra = parseFloat(s[m[6]:m[7]]) / 60.0
		} else if m[8] >= 0 {
			extra = parseFloat("0" + s[m[8]:m[9]])
		}
	}
	return (float64(deg) + extra) * sign
}

func decimalLongitude(s string) float64 {
	m := lonRe.FindStringSubmatchIndex(s)
	if m == nil {
		return 0.0
	}
	sign := 1.0
	if m[2] >= 0 && m[3] > m[2] {
		c := s[m[2]]
		if c == 'W' || c == 'w' || c == '-' {
			sign = -1.0
		}
	}
	deg := parseUint(s[m[4]:m[5]])
	extra := 0.0
	if deg != 180 {
		if m[6] >= 0 {
			extra = parseFloat(s[m[6]:m[7]]) / 60.0
		} else if m[8] >= 0 {
			extra = parseFloat("0" + s[m[8]:m[9]])
		}
	}
	return (float64(deg) + extra) * sign
}

func parseTimeSec(s string) int {
	m := timeRe.FindStringSubmatchIndex(s)
	if m == nil {
		return 0
	}
	p1 := parseUint(s[m[2]:m[3]])
	if m[6] >= 0 {
		p2 := 0
		if m[4] >= 0 {
			p2 = parseUint(s[m[4]:m[5]])
		}
		p3 := parseUint(s[m[6]:m[7]])
		return (p1*60+p2)*60 + p3
	}
	if m[4] >= 0 {
		p2 := parseUint(s[m[4]:m[5]])
		return p1*60 + p2
	}
	return p1
}

func appendFormattedTime(b *strings.Builder, totalSec int) {
	if totalSec < 0 {
		b.WriteByte('-')
		totalSec = -totalSec
	}
	sec := totalSec % 60
	totalMin := totalSec / 60
	hrs := totalMin / 60
	mins := totalMin % 60
	var numBuf [16]byte
	if hrs > 0 {
		b.Write(strconv.AppendInt(numBuf[:0], int64(hrs), 10))
		b.WriteByte(':')
		if mins < 10 {
			b.WriteByte('0')
		}
	}
	b.Write(strconv.AppendInt(numBuf[:0], int64(mins), 10))
	b.WriteByte(':')
	if sec < 10 {
		b.WriteByte('0')
	}
	b.Write(strconv.AppendInt(numBuf[:0], int64(sec), 10))
}

func formatTime(totalSec int) string {
	var b strings.Builder
	b.Grow(10)
	appendFormattedTime(&b, totalSec)
	return b.String()
}

type geoLocation struct {
	lat float64
	lon float64
}

type waypoint struct {
	name string
	lat  float64
	lon  float64
}

func distanceTo(a, b geoLocation) float64 {
	dLat := toRadians(b.lat - a.lat)
	dLon := toRadians(b.lon - a.lon)
	sLat := math.Sin(dLat / 2.0)
	sLon := math.Sin(dLon / 2.0)
	h := sLat*sLat + math.Cos(toRadians(a.lat))*math.Cos(toRadians(b.lat))*sLon*sLon
	c := 2.0 * math.Atan2(math.Sqrt(h), math.Sqrt(1.0-h))
	return earthRadius * c
}

func bearingFrom(dest, origin geoLocation) float64 {
	dLon := toRadians(dest.lon - origin.lon)
	destLat := toRadians(dest.lat)
	origLat := toRadians(origin.lat)
	y := math.Sin(dLon) * math.Cos(destLat)
	x := math.Cos(origLat)*math.Sin(destLat) - math.Sin(origLat)*math.Cos(destLat)*math.Cos(dLon)
	return fmod360(toDegrees(math.Atan2(y, x)) + 720.0)
}

func locationFrom(origin geoLocation, bearing, dist float64) geoLocation {
	brgRad := toRadians(bearing)
	origLat := toRadians(origin.lat)
	angDist := dist / earthRadius
	latRad := math.Asin(math.Sin(origLat)*math.Cos(angDist) + math.Cos(origLat)*math.Sin(angDist)*math.Cos(brgRad))
	lonRad := toRadians(origin.lon) + math.Atan2(math.Sin(brgRad)*math.Sin(angDist)*math.Cos(origLat), math.Cos(angDist)-math.Sin(origLat)*math.Sin(latRad))
	return geoLocation{lat: toDegrees(latRad), lon: toDegrees(lonRad)}
}

var engineFuels = [6]float64{2.0, 8.0, 27.0, 22.0, 15.0, 11.0}
var engineTases = [6]int{0, 0, 105, 125, 142, 95}

func engineFuel(eng int) float64 { return engineFuels[eng] }
func engineTas(eng int) int      { return engineTases[eng] }

func setsLocFromPrev(kind int) bool {
	return kind == 3 || kind == 4 || kind == 6 || kind == 7
}

type leg struct {
	kind              int
	fix               string
	location          geoLocation
	originalLocation  geoLocation
	hasOrigLoc        bool
	course            int
	distance          float64
	trueAirspeed      int
	windDir           int
	windSpeed         int
	heading           int
	estGS             float64
	startFlightTiming bool
	stopFlightTiming  bool
	engine            int
	fuelFlow          float64
	distanceRemaining float64
	ete               int
	hasEte            bool
	estTimeRemaining  int
	estFuel           float64
	altitude          int
	climbTime         int
	extraTurns        int
	takeoffBearing    int
	takeoffDist       float64
}

func makeLeg(kind int, fix string, loc geoLocation, engine int) leg {
	return leg{
		kind:              kind,
		fix:               fix,
		location:          loc,
		startFlightTiming: kind == 5,
		stopFlightTiming:  kind == 2,
		engine:            engine,
	}
}

func appendLegFixName(b *strings.Builder, l *leg) {
	var numBuf [24]byte
	switch l.kind {
	case 0:
		b.WriteString(l.fix)
	case 1:
		b.WriteString(l.fix)
		b.WriteString("|Start")
	case 2:
		b.WriteString(l.fix)
		b.WriteString("|Timing")
	case 3:
		b.WriteString("Taxi|")
		appendFormattedTime(b, l.ete)
	case 4:
		b.WriteString("Runup|")
		appendFormattedTime(b, l.ete)
	case 5:
		b.WriteString("Takeoff")
		eteVal := 120
		if l.hasEte {
			eteVal = l.ete
		}
		if eteVal != 120 {
			b.WriteByte('|')
			appendFormattedTime(b, eteVal)
		}
		if l.takeoffDist > 0.0 {
			b.WriteByte('|')
			b.Write(strconv.AppendInt(numBuf[:0], int64(l.takeoffBearing), 10))
			b.WriteByte('@')
			b.Write(strconv.AppendFloat(numBuf[:0], l.takeoffDist, 'f', 1, 64))
		}
	case 6:
		b.WriteString("Climb|")
		b.Write(strconv.AppendInt(numBuf[:0], int64(l.altitude), 10))
		b.WriteByte('|')
		appendFormattedTime(b, l.ete)
	case 7:
		b.WriteString("Pattern|")
		appendFormattedTime(b, l.ete)
	case 8:
		b.WriteString("Left")
		if l.extraTurns > 0 {
			b.WriteString("|+")
			b.Write(strconv.AppendInt(numBuf[:0], int64(l.extraTurns), 10))
		}
	default:
		b.WriteString("Right")
		if l.extraTurns > 0 {
			b.WriteString("|+")
			b.Write(strconv.AppendInt(numBuf[:0], int64(l.extraTurns), 10))
		}
	}
}

func updateDistAndBearing(l *leg, otherLoc geoLocation) {
	l.distance = distanceTo(l.location, otherLoc)
	l.course = int(math.Round(bearingFrom(l.location, otherLoc)))
	if !l.hasEte && l.estGS != 0.0 {
		l.ete = int(math.Round((l.distance * 3600.0) / l.estGS))
		l.hasEte = true
	}
	if l.hasEte && l.ete != 0 {
		l.estFuel = l.fuelFlow * (float64(l.ete) / 3600.0)
	}
}

func updateForWind(l *leg) {
	if l.windSpeed == 0 || l.trueAirspeed == 0 {
		l.heading = l.course
		l.estGS = float64(l.trueAirspeed)
		return
	}
	wRad := toRadians(float64(l.windDir))
	cRad := toRadians(float64(l.course))
	tas := float64(l.trueAirspeed)
	ws := float64(l.windSpeed)
	swc := (ws / tas) * math.Sin(wRad-cRad)
	if math.Abs(swc) > 1.0 {
		return
	}
	h := cRad + math.Asin(swc)
	if h < 0.0 {
		h += twoPi
	}
	if h > twoPi {
		h -= twoPi
	}
	gs := tas*math.Sqrt(1.0-swc*swc) - ws*math.Cos(wRad-cRad)
	if gs < 0.0 {
		return
	}
	l.estGS = gs
	l.heading = int(math.Round(toDegrees(h)))
}

const faaWaypointsSrc = "09CL,39.1120635556,-121.055188583;0CN1,37.4521777778,-120.764758333" +
	";28CA,36.9624472222,-120.630182778;2CL9,38.3343572222,-121.30356;5CL3,37.667985,-121.198549722" +
	";67CA,37.0727225,-120.378233333;77NV,39.8466666667,-119.686666667;9CL0,37.4707683333,-120.844093889" +
	";ABI,32.4813280556,-99.8634580556;ACUFF,32.1815055556,-96.6108416667" +
	";ALBAS,33.5996333333,-118.077822222;ALDER,46.8215611111,-122.414219444" +
	";ALFOR,44.3082583333,-123.151994444;ALTAM,37.8121722222,-121.747094444" +
	";ANEEL,32.3935916667,-102.846036111;AVE,35.6469755556,-119.978605556" +
	";AWALI,37.6286944444,-120.552711111;BALBO,33.6004583333,-117.838791667" +
	";BAYTS,42.0776388889,-123.109255556;BDDRO,29.9521472222,-94.5635361111" +
	";BEIRA,40.5107055556,-122.407566667;BEREN,37.0498055556,-119.977475;BLUBL,30.3045611111,-96.303025" +
	";BROKN,42.7604083333,-122.964802778;BTG,45.7478111111,-122.591536667" +
	";C83,37.8284444444,-121.625833333;CA67,37.5479872222,-121.204936944;CADES,32.1939833333,-98.662125" +
	";CANBY,45.3105694444,-122.764891667;CAPTI,32.2764833333,-95.6583833333" +
	";CAPTO,38.6722083333,-121.624319444;CARIF,33.0385972222,-117.332705556" +
	";CASHS,47.4059166667,-120.458413889;CASRA,36.5988555556,-121.538191667" +
	";CASTA,34.5327972222,-118.726591667;CATHY,31.6698944444,-81.1714666667" +
	";CCR,38.0449205556,-122.045208333;CELTC,32.1692055556,-97.4065888889" +
	";CHARL,47.4723944444,-114.122905556;CHATY,34.2424138889,-118.583375" +
	";CIDUG,47.0078027778,-122.382730556;CITIE,36.4306472222,-120.562858333" +
	";CL01,36.8999483333,-120.6676825;CL84,37.38827,-120.927427222;COBOK,29.8084805556,-81.1126972222" +
	";COKES,29.5549305556,-81.1126972222;COSBI,29.9549694444,-94.9284805556" +
	";COUGA,46.0920083333,-122.677386111;COUTH,30.2995305556,-96.225475;CQY,32.1857222222,-96.2181027778" +
	";CROIT,38.0562222222,-122.194375;CUNUR,47.4087305556,-120.578663889" +
	";CURTI,43.6916611111,-123.140141667;CZQ,36.8843222222,-119.815145278;DANAH,33.4810055556,-117.698375" +
	";DEANO,34.3166638889,-119.41645;DELNO,35.7160472222,-119.214091667" +
	";DOBYS,40.9718083333,-115.874488889;EAT,47.3996925,-120.2108275;EBTUW,37.3231305556,-120.247552778" +
	";ECA,37.833605,-121.171376944;EDOBE,47.4666666667,-114.933863889;EHF,35.4845547222,-119.097293611" +
	";EMADE,44.9264138889,-122.914847222;EPAFY,47.5413222222,-117.870455556" +
	";EPH,47.3779188889,-119.424003889;EUG,44.1209008333,-123.222829167" +
	";EXERT,33.8777611111,-118.846091667;EYPOF,38.8676888889,-121.686791667;FALSE,29.95125,-94.4672527778" +
	";FERMY,33.7334138889,-118.219411111;FITGA,47.4135833333,-120.799402778" +
	";FJS,41.4496691667,-122.8064475;FLECK,32.3810388889,-99.5293083333" +
	";FOLDS,40.7379333333,-122.502969444;FRAME,36.6129833333,-119.673758333" +
	";GECKE,32.4784361111,-102.992222222;GEENI,32.2054777778,-98.9530694444" +
	";GEG,47.5649458333,-117.626885833;GILRO,37.0462833333,-121.568544444" +
	";GMN,34.8040286111,-118.861360278;GNNET,45.1043722222,-122.845625;GONGS,39.7433944444,-122.050369444" +
	";GRIDD,39.3274138889,-121.835416667;GRIME,39.0137027778,-121.733836111;GTF,47.44998,-111.412164722" +
	";HAGRO,36.5296027778,-121.469091667;HANIM,47.4703527778,-114.516275;HENCE,36.924625,-121.430377778" +
	";HERMO,33.8589861111,-118.352905556;HILIE,47.5181472222,-116.689702778" +
	";HIPRR,47.5261611111,-116.839761111;HOB,32.6382375,-103.269298889;HONEZ,37.7884638889,-120.713519444" +
	";HOOKK,30.36,-97.2030222222;HOTAR,30.6398111111,-81.1126972222;HURSI,33.1704388889,-117.388116667" +
	";IAH,29.9569172222,-95.3457191667;ILEXY,30.3527777778,-97.0792944444;JAYJO,30.33715,-96.8150138889" +
	";JEN,32.1595888889,-97.8776805556;JETSO,29.9089222222,-81.1126944444" +
	";JINGO,39.6501861111,-122.001947222;JOPDO,32.8631527778,-117.259211111;KBFI,47.53,-122.301972222" +
	";KBFL,35.4338611111,-119.057666667;KBPT,29.9508333333,-94.0206944444" +
	";KDAB,29.1799166667,-81.0580555556;KEDC,30.3974931389,-97.5663935;KELER,31.9187222222,-81.1858722222" +
	";KELPS,33.3242,-117.515052778;KENV,40.7187222222,-114.028666667;KGGG,32.3840144444,-94.7114866667" +
	";KGTF,47.4823581389,-111.370230361;KHHR,33.9228397222,-118.335187222" +
	";KHWD,37.6589285278,-122.121737167;KIKII,35.4444416667,-120.45695;KLSN,37.0638888889,-120.869861111" +
	";KMYF,32.8157222222,-117.139583333;KOLER,42.7680444444,-123.293925" +
	";KRAUZ,33.5470583333,-117.775980556;KRBG,43.2393361667,-123.355849139;KRNT,47.4931388889,-122.21575" +
	";KROW,33.3015555556,-104.530555556;KSAV,32.1275833333,-81.2021388889" +
	";KSCK,37.8941666667,-121.238305556;KSEA,47.4498888889,-122.311777778" +
	";KSJC,37.3629923889,-121.928620778;KSPZ,39.4030555556,-119.251194444" +
	";KSTS,38.5096944444,-122.812888889;KTCY,37.6888959167,-121.441575028" +
	";KWLW,39.5157558889,-122.217275444;LAPOW,37.1978527778,-120.123472222" +
	";LATON,36.3762805556,-119.551316667;LAX,33.9331486111,-118.432011389" +
	";LEANN,41.9484305556,-122.857594444;LICKE,37.1599111111,-121.698158333" +
	";LIN,38.0745805556,-121.003858056;LIPWO,42.2302361111,-122.886822222" +
	";LUCAB,36.0168527778,-120.962452778;MAGOT,44.673625,-123.012494444;MALAY,46.422775,-122.760913889" +
	";MCKEN,46.8676944444,-122.562616667;MERLI,42.4790777778,-123.253719444" +
	";MERMA,33.8958083333,-118.712358333;MIDDS,33.6742388889,-117.925777778" +
	";MINOE,33.5042694444,-117.97725;MLP,47.4569030556,-115.646045;MOD,37.6273747222,-120.9578675" +
	";MOURN,42.9916472222,-123.007841667;NEBBY,37.5538305556,-120.477630556" +
	";NORMY,47.4295527778,-121.721225;NV30,39.9665816667,-117.827625;O02,39.8185277778,-120.352805556" +
	";O27,37.7563333333,-120.800194444;OAKEY,38.0566194444,-121.671830556" +
	";OCN,33.2406338889,-117.417720833;OED,42.4795741667,-122.912933611" +
	";OKARE,45.9133722222,-122.564638889;ONALS,46.63585,-122.664247222;OSWEG,45.4225277778,-122.720738889" +
	";OTTIF,32.3461305556,-95.2178944444;OWOSE,47.4370194444,-118.886019444" +
	";OXVEV,36.9761388889,-119.905091667;OZALI,47.3934055556,-119.963127778" +
	";PACIF,33.2858861111,-117.748033333;PANOS,36.6898472222,-121.199086111" +
	";PAPLE,42.3171305556,-123.226333333;PATYY,37.4915555556,-121.049980556" +
	";PDX,45.5936955556,-122.606270556;PIXEY,36.0934916667,-119.406394444" +
	";PIZON,32.1686972222,-102.461063889;PONDD,35.8238861111,-119.268347222" +
	";POPPR,33.8426583333,-118.288305556;POZOE,35.1618055556,-120.247625;PRB,35.6724627778,-120.6271075" +
	";PXN,36.7154586111,-120.778683611;RANCK,36.5916388889,-121.102880556" +
	";RAWER,45.2356444444,-122.794316667;RBG,43.1824216667,-123.352237778" +
	";RBL,40.0989097222,-122.236350278;RDD,40.5045625,-122.291701389;REDIN,32.9510722222,-117.399736111" +
	";ROARK,45.9119722222,-122.632347222;ROM,36.1403780556,-120.664918611" +
	";ROPES,47.5414083333,-117.136005556;RZS,34.5095336111,-119.770991667" +
	";SAC,38.4437452778,-121.551649444;SADDE,34.0389944444,-118.764633333" +
	";SAGIN,43.8567611111,-123.171794444;SARDO,36.0872583333,-120.793194444" +
	";SEA,47.4353733333,-122.309616389;SGD,38.1793597222,-122.373151389;SHATA,40.65335,-122.467369444" +
	";SHEDD,44.4758,-123.088225;SHIMY,47.4620333333,-112.120091667;SHINA,29.9496055556,-94.310075" +
	";SICUM,32.1704194444,-98.11295;SJC,37.3747113889,-121.944666944;SLI,33.7833011111,-118.054758333" +
	";SNOWE,32.2535277778,-95.8015055556;SNS,36.6638363889,-121.603184722" +
	";STARY,31.2013055556,-81.1445777778;SUBER,30.4568027778,-81.1126277778" +
	";SUNOL,37.6055305556,-121.810280556;SWANI,32.2209944444,-96.0025833333" +
	";TAFTO,35.1575638889,-119.325361111;TALEM,42.1471388889,-122.878194444" +
	";TALUM,39.4135972222,-121.879672222;TAYTO,40.6074444444,-122.448091667;TNV,30.2885263889,-96.05824" +
	";TOUTL,46.0233361111,-122.546705556;TRIOS,29.9530944444,-94.6782583333" +
	";TURLO,37.4297388889,-120.353752778;TURNO,44.8474333333,-122.951022222" +
	";TWINE,34.3096944444,-118.616477778;ULENY,36.86165,-121.368163889;UYOKA,37.227125,-120.152458333" +
	";UZEHE,42.727375,-122.958677778;VISTO,38.1940833333,-121.629316667" +
	";VPDUB,37.7010388889,-121.922733333;VTU,34.1150591667,-119.049491667;WIGGL,36.4214,-121.36145" +
	";WILMA,33.7711583333,-118.259488889;WINIM,47.4109555556,-120.676763889" +
	";WIPES,47.4129305556,-119.108172222;WRAPS,37.8579444444,-120.783744444" +
	";WYNNR,35.1177083333,-120.215108333;YUBBA,39.1238277778,-121.769380556" +
	";ZIQOR,34.4638138889,-119.686647222;ZOSKU,32.186525,-98.4821472222" +
	";ZUNAS,41.8594916667,-122.848436111;ZUSDA,32.5160916667,-103.057333333"

const faaAirwaysSrc = "V107:LAX,STABO,SMO,BAYST,SADDE,GUYBE,GINNA,FIM,PIRUE,REYES,DERBB,AVE,CITIE,PXN,CATHE,VINCO,MABRY,MISON,IMPLY,DECOT,OAK,COMMO,MICRA,PYE,BOARS" +
	";V113:MQO,JEDGI,PRB,ROM,PXN,PATYY,MOD,LIN,KATSO,SPOOK,RICHY,HUYJO,FMG,NICER,ROBUD,GOWZE,SDO,REO,RENOL,BOI,PLUTO,LKT,FANID,JUNKA,SLIPP,CPN,EVVER,HUDVU,LOCIS,UGACE,HLN,HONVI,ANNEM,LINGE,AXABE,LWT" +
	";V120:SEA,TAGOR,NORMY,FITGA,WINIM,CUNUR,CASHS,EAT,OZALI,EPH,WIPES,OWOSE,EPAFY,GEG,EPENE,JURSY,KARPS,MLP,EDOBE,HANIM,CHARL,SHIMY,GTF,JAYKE,YOGOS,ZEKEL,UFXIT,LWT,CIWXU,ESTRO,MLS,DIXLE,DPR,TUZCO,NENOE,PIR,ELREE,KAATS,MHE,YUGUL,FRYRE,FSD,BILOO,HAYNS,GRUVE,ONTIJ,BANCO,HAYOR,JUGTO,MCW,AREDA,SEATS,ALO" +
	";V137:NOVOS,IPL,BRAWL,ZUNGU,HENOM,TRM,PSP,WHETO,MORON,ARRAN,HITOP,HESPE,PURPS,PMD,MOLTT,VICKY,JEFFY,GMN,TAFTO,AVE,NEFDE,OKEEF,ROM,ZURET,CANRI,SNS" +
	";V16:LAX,DODGR,LAHAB,PRADO,WISUP,PDZ,EDITS,SETER,BANDS,GARNE,PSP,CONES,BLH,JAROZ,SODSE,VICKO,BXK,ALLIS,PERKY,AVONA,PXR,TUKEE,SACAT,IFNUR,JIPON,RIYCO,GICGE,TOTEC,PICLI,PIMMA,TUS,SSO,ANIMA,DARCE,CUS,HANCH,ELP,GIFEN,RIOWE,SFL,DILLI,CAVRN,FEVOM,INK,JUGUD,GOMIT,PIZON,MERGE,TARZN,BGS,WEEPE,LORAN,TREAT,MERKE,ABI,ROGEE,CIYAL,GACEB,SHAKY,HIBIS,UKW,ZUMKI,BYP,OKUCI,MONTE,RAKOC,PRX,LENYI,GIGVE,TXK,KECEC,HOSES,SPARO,BUNNS,HUTOR,IYUNE,PBF,BUCAY,KIYEL,UJM,JEPOB,WSTON,YUGPU,HLI,JKS,POLAN,LEARY,SYI,KEYSE,FOSUL,WAKEE,MCMIN,LAUNS,HCH,BUCKY,SWASO,VXV,PENCE,WHINS,OTWAY,TAKEN,HMV,DAMAS,STOVE,SPEEL,MAXME,PSK,BUFIY,ROA,GOOZE,HEMEV,OTINE,LYH,LOSEC,CONCO,VOUCH,SHEPS,CRUMB,FAK,RIC,SVILL,TAPPA,DUPEY,COLIN,PXT,GOFER,CHURK,GARED,CHOPS,ORETE,HEDGE,RIDGY,CANNY,ENO,BRIEF,VCN,LEBVE,CYN,WHITE,DIXIE,MOVFA,JFK,KEEPM,TRANZ,JAFFY,CCC,KEYED,VIKKY,CREAM,FLIBB,YODER,KURTY,SALEM,ORW,JEWIT,FOSTY,HEFTY,WOONS,MILIS,BOS" +
	";V2:SEA,VAMPS,BANDR,BEEZR,ELN,BOVYA,DOFDO,EDSEW,UDECU,PLUSS,MWH,BATUM,SUBDY,ZOOMR,YICUB,GANGS,GEG,ROPES,HIPRR,HILIE,MLP,LIBRE,ALTON,MSO,SPUNK,BAMBE,PIXXI,RICHD,HLN,CUSRI,SWEDD,CONNS,NUKUW,LVM,SUBKY,REEPO,COLUS,NARUW,BIL,KOXMY,NIBBE,CONUK,ASHLI,MLS,KIXCO,UMWEL,QATSA,RUNYO,DIK,POCIG,SOXOW,ULLIN,SAILM,HIPNU,BIS,ZOLUN,STIEL,TAPNN,JMS,HUHJO,CHAFE,HONET,FAR,WIRDE,PANIC,TILER,AXN,OBARE,OKOMY,TLBAT,SODIE,GEP,ZASKY,KANAC,PRESS,MANIE,TROLL,PEGGS,ODI,WEBYE,HIRUM,LNR,OGUYU,NEGUS,IMMES,MSN,DREAR,WAITS,BAE,IRITE,CARNA,PROOT,SUDDS,LYSTR,MINNY,MKG,WALKS,SARAN,LAN,BAMBY,SVM,DELOW,SPICA,WOLIS,DUSUT,YQO,JARVS,MOAWK,MYPAL,WELLA,VICCU,SUSKE,HIDUB,BUF,CLUNG,MONCK,ROC,LORTH,MAGEN,KONDO,WIFFY,SYR,FAYET,STODA,VASTS,UCA,NORSE,MARIA,ALB,WARUV,GRAVE,GRISY,WARIC,HURLY,GDM" +
	";V222:ELP,GIFEN,RIOWE,SFL,HOBAN,FST,OZMOS,KEMPL,JCT,ARPER,STV,GOBBY,BETTI,MARCS,CRAYS,IDU,SEALY,IAH,COSBI,TRIOS,BDDRO,FALSE,SHINA,BPT,WASPY,LCH,HATHA,MAXON,BOZAN,MOGAN,WRACK,LESTE,NEMRY,MCB,CETDA,WOBAK,LBY,LIGIC,PICAN,YARBO,MVC,PICKS,JEFER,ALOON,MGM,PETOC,MARST,KENTT,YARBE,TIMMY,LGC,HONIE,TIROE,LOGEN,WOMAC,MACEY,CORCE,ODF,CALOK,SUNET,FREEZ,SUG,GENOD,SWENK,VAESE,BZM,RIVYR,BURCH,FREON,HENBY,PIGGS,AYARA,LYH" +
	";V23:MZB,CARIF,HURSI,OCN,KELPS,DANAH,KRAUZ,BALBO,MIDDS,SLI,POPPR,HERMO,LAX,CHATY,TWINE,CASTA,GMN,GRAPE,LAMPE,EHF,DELNO,PONDD,PIXEY,LATON,FRAME,CZQ,OXVEV,BEREN,LAPOW,UYOKA,EBTUW,TURLO,NEBBY,AWALI,HONEZ,WRAPS,LIN,GALTS,SAC,CAPTO,EYPOF,GRIME,YUBBA,GRIDD,TALUM,JINGO,GONGS,RBL,BEIRA,TAYTO,SHATA,FOLDS,FJS,ZUNAS,LEANN,TALEM,LIPWO,OED,UZEHE,BROKN,MOURN,CURTI,SAGIN,EUG,ALFOR,SHEDD,MAGOT,TURNO,EMADE,GNNET,RAWER,CANBY,OSWEG,BTG,ROARK,COUGA,MALAY,ONALS,MCKEN,SEA,PAE,AMEKE,IWANY,BEZOV,EGRET,ACORD,HUH,YVR" +
	";V25:MZB,REDIN,PACIF,MINOE,ALBAS,FERMY,WILMA,HERMO,LAX,MERMA,EXERT,VTU,DEANO,ZIQOR,RZS,WYNNR,POZOE,KIKII,PRB,LUCAB,WIGGL,HAGRO,CASRA,SNS,MOVER,SANTY,SAPID,OSI,SFO,SUTRO,GOBBS,STINS,PYE,FREES,GETER,LAPED,GRENY,RBL,HOMAN,ITMOR,GARSA,KAGYE,MUREX,LMT,SPRAG,FESOD,OCTAD,DSD,HERBS,YONKU,CUPRI,GASHE,KUKTE,JIREN,LTJ,YABLU,GUBSE,MUDLE,YKM,CIDOG,ELN,AYISO,BEEHI,EAT" +
	";V299:LAX,SADDE,VTU,ACRAT,FIM,ZUWNI,WOTOK,GMN" +
	";V306:JCT,CORVY,FLIES,AMUSE,CWK,HOOKK,ILEXY,JAYJO,BLUBL,COUTH,TNV,GOMER,ZMSKL,CLEEP,DAS,KIELL,SILBE,KUUPR,OFERS,STRUT,LCH" +
	";V334:SJC,SUNOL,ALTAM,OAKEY,VISTO,SAC" +
	";V437:DHP,PIONN,BRIKL,ENVER,HEDLY,PHK,MODOE,SMERE,TPSTR,MLB,AWINY,OVIDO,KIZER,OMN,COKES,COBOK,JETSO,SUBER,HOTAR,STARY,CATHY,KELER,SAV,YUHVY,NOMAS,TERLY,BAGGY,JACKE,CULAP,CHS,GINNE,HERMN,MUGSE,WESEL,FILLI,NUTAL,FLO" +
	";V485:VTU,HENER,OHIGH,FLW,REDDE,ROM,RANCK,PANOS,ULENY,HENCE,GILRO,LICKE,SJC" +
	";V495:XX,HUH,APDON,TECUV,BUICK,YYJ,IDNEY,CONDI,DISCO,CDGPN,ORCUS,JIGEB,WATTR,JAWBN,DIGGN,LOFAL,SEA,CIDUG,ALDER,TOUTL,OKARE,BTG,ENDZZ,UBG,BREAF,ADLOW,CVO,HORTE,NOTTI,VAUGN,RBG,KOLER,MERLI,PAPLE,BAYTS,FJS" +
	";V574:CWK,MOUZE,TNV,IAH,REHAB,INNIS,DAETN,DAYBO,DAS,BPT,WASPY,LCH" +
	";V62:GUP,HERET,CROIN,CABZO,PEDRA,ZIASE,HEGMI,SAF,ECISA,RENCO,TAFOY,ACH,FLUTY,SELPE,TXO,SPADE,LBB,HYDRO,WABVI,ROTAN,ABI,FLECK,GEENI,CADES,ZOSKU,SICUM,JEN" +
	";V68:MTJ,DEYUC,ETL,HAVWU,DVC,YURVE,CEZ,PLATA,RSK,OTINS,HUXZI,PEDRA,ABQ,BEANN,CABUS,WARRE,CNX,REYOK,HONDS,JOGPO,CME,WOKUM,HAGER,WEDUT,KUCEY,YOYUR,HOB,ZUSDA,GECKE,ANEEL,PIZON,MAF,MIPEE,JOKES,DEWEY,STEEP,TANKR,SJT,EDWAR,JCT,CSI,BENEY,MEDIN,REUBE,SAT,CRISS,TROOP,BRAUN,MARCS,CRAYS,IDU,SEALY,DREWZ,HUB" +
	";V94:BLH,JAROZ,SODSE,VICKO,SADLL,GBN,POTER,TFD,TOTEC,CROME,ITEMM,DEPHE,SSO,KUNRE,FAAST,DMN,AXARY,SEMRE,ZAXOX,CRATT,COSES,MOLLY,WIKKR,WATEX,EWM,SFL,DILLI,CAVRN,FEVOM,INK,YOGSU,MAF,BYPAS,TAYOL,HYMAN,SHEPP,TQA,MEDLY,SITNA,GEENI,CADES,ZOSKU,SICUM,JEN,CELTC,ACUFF,CQY,SWANI,SNOWE,CAPTI,OTTIF,GODHO,GGG,TUYPO,GIDER,BEKEN,LUCEN,EMG,JENNA,WETER,YAKUC,MLU,GALIO,HEGOG,AVONS,GLH,BARGE,DEYEV,AKAYI,CRINK,ZETUR,VOSFY,HLI,JKS,VALER,ROGOE,TEACH,SPARE,OSAYI,BWG"

type userWpSpec struct {
	name string
	lat  string
	lon  string
}

var userWpSpecs = []userWpSpec{
	{"Oilcamp", "36.68471", "-120.50277"},
	{"I5.Westshields", "36.77774", "-120.72426"},
	{"I5.165", "36.93022", "-120.84068"},
	{"I5.VOLTA", "37.01419", "-120.92878"},
	{"PT.ALPHA", "37.05665", "-120.96990"},
	{"Jellysferry", "N40 19.037", "W122 11.359"},
	{"Howie", "N40 21.893", "W122 13.042"},
	{"Hale", "N39 33.621", "W119 14.438"},
	{"Winnie", "N40 50.499", "W114 12.595"},
	{"WindRiver", "N42 43.733", "W108 38.800"},
	{"Buff", "N43 59.455", "W103 16.171"},
	{"Omega", "N44 53.388", "W95 38.935"},
	{"Paul", "N43 22.027", "W89 37.111"},
	{"MicrowaveSt", "N40 24.89", "W117 12.37"},
	{"RanchTower", "N41 6.16", "W115 5.43"},
	{"FremontIsland", "N41 10.49", "W112 20.64"},
	{"Tremonton", "N41 42.86", "W112 11.05"},
	{"Farson", "N42 6.40", "W109 26.95"},
	{"Midwest", "N43 24.49", "W109 16.68"},
	{"Bill", "N43 13.96", "W105 15.60"},
	{"MMNHS", "N43 52.67", "W101 57.65"},
	{"Towers", "N43 34.25", "W92 25.64"},
	{"IsletonBridge", "N38 10.32", "W121 35.62"},
	{"Mystery15", "N38 46.22", "W122 34.25"},
	{"Paskenta", "N39 53.13", "W122 32.36"},
	{"Bonanza", "N42 12.15", "W121 24.53"},
	{"Silverlake", "N43 07.41", "W121 03.74"},
	{"Millican", "N43 52.75", "W120 55.13"},
	{"Goering", "N44 05.751", "W120 56.834"},
	{"Constantia2", "N39 56.068", "W120 0.831"},
	{"Hallelujah2", "N39 46.509", "W120 2.336"},
	{"Thunderhill", "N39 32.36", "W122 19.83"},
	{"CascadeHighway", "N40 46.63", "W122 19.12"},
	{"Eagleville", "N41 18.73", "W120 3.00"},
	{"DuckLakePass", "N41 3.00", "W120 3.00"},
}

type planSpec struct {
	name          string
	route         string
	expectedRoute string
	expectedTotal string
	expectedGate  string
}

var planSpecs = []planSpec{
	{"Rally Practice 1", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 CA67 0CN1 28CA 126kts I5.165 PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 CA67 0CN1 28CA 126kts I5.165 PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", "52:05", "44:35"},
	{"Rally Practice 2", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 ECA 343@4 5CL3 67CA 314@12 126kts I5.165 126kts PT.ALPHA|Timing  126kts KLSN Pattern|0:45 Taxi|2:00", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 ECA 343@4 5CL3 67CA 314@12 126kts I5.165 126kts PT.ALPHA|Timing 126kts KLSN Pattern|0:45 Taxi|2:00", "1:03:44", "56:14"},
	{"Rally Practice 3", "KTCY|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|3500|5:00 O27 67CA OILCAMP I5.WESTSHIELDS I5.165 I5.VOLTA PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", "KTCY|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|3500|5:00 O27 67CA Oilcamp I5.Westshields I5.165 I5.VOLTA PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", "1:06:20", "58:50"},
	{"Rally Practice 4", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 62@3 9CL0 342@9 CL84 28CA 315@10 126kts I5.165 126kts PT.ALPHA|Timing  126kts KLSN Pattern|0:45 Taxi|2:00", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 62@3 9CL0 342@9 CL84 28CA 315@10 126kts I5.165 126kts PT.ALPHA|Timing 126kts KLSN Pattern|0:45 Taxi|2:00", "54:32", "47:02"},
	{"Rally Practice 5", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|7:00 O27 9CL0 CL01 I5.165 PT.ALPHA KLSN Pattern|0:45 Taxi|2:00", "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|7:00 O27 9CL0 CL01 I5.165 PT.ALPHA KLSN Pattern|0:45 Taxi|2:00", "1:01:43", "54:13"},
	{"2014 HWD Rally Leg 1", "KHWD|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|4:35 VPDUB Climb|8500|6:25 2CL9 Left|+1 09CL Left|+1 O02 Left|+1 77NV Left 126kts HALE|Timing KSPZ Pattern|0:45 Taxi|2:00", "KHWD|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|4:35 VPDUB Climb|8500|6:25 2CL9 Left|+1 09CL Left|+1 O02 Left|+1 77NV Left 126kts HALE|Timing KSPZ Pattern|0:45 Taxi|2:00", "1:52:28", "1:44:58"},
	{"2014 HWD Rally Leg 2", "KSPZ|Start Taxi|4:00 Runup|0:30 Taxi|1:00 Takeoff Climb|7500|9:00 NV30 Left MicrowaveSt Left DOBYS Left RanchTower Left 126kts Winnie|Timing KENV Pattern|0:45 Taxi|2:00", "KSPZ|Start Taxi|4:00 Runup|0:30 Taxi|1:00 Takeoff Climb|7500|9:00 NV30 Left MicrowaveSt Left DOBYS Left RanchTower Left 126kts WINNIE|Timing KENV Pattern|0:45 Taxi|2:00", "2:03:43", "1:58:13"},
	{"San Jose to San Diego", "KSJC LICKE SNS V25 REDIN KMYF", "KSJC LICKE SNS CASRA HAGRO WIGGL LUCAB PRB KIKII POZOE WYNNR RZS ZIQOR DEANO VTU EXERT MERMA LAX HERMO WILMA FERMY ALBAS MINOE PACIF REDIN KMYF", "2:40:16", ""},
	{"San Diego to San Jose", "KMYF JOPDO CARIF V23 LAX V299 VTU V25 PRB SARDO RANCK V485 LICKE KSJC", "KMYF JOPDO CARIF HURSI OCN KELPS DANAH KRAUZ BALBO MIDDS SLI POPPR HERMO LAX SADDE VTU DEANO ZIQOR RZS WYNNR POZOE KIKII PRB SARDO RANCK PANOS ULENY HENCE GILRO LICKE KSJC", "2:38:48", ""},
	{"San Jose to Renton", "KSJC SUNOL RBL V23 SEA KRNT", "KSJC SUNOL RBL BEIRA TAYTO SHATA FOLDS FJS ZUNAS LEANN TALEM LIPWO OED UZEHE BROKN MOURN CURTI SAGIN EUG ALFOR SHEDD MAGOT TURNO EMADE GNNET RAWER CANBY OSWEG BTG ROARK COUGA MALAY ONALS MCKEN SEA KRNT", "4:23:52", ""},
	{"Renton to Willows", "KRNT SEA V495 BTG V23 RBL KWLW", "KRNT SEA CIDUG ALDER TOUTL OKARE BTG OSWEG CANBY RAWER GNNET EMADE TURNO MAGOT SHEDD ALFOR EUG SAGIN CURTI MOURN BROKN UZEHE OED LIPWO TALEM LEANN ZUNAS FJS FOLDS SHATA TAYTO BEIRA RBL KWLW", "3:27:06", ""},
	{"SJC to SEA #1", "ksjc sunol 135kts 300@12 rdd 0kts pdx ksea", "KSJC SUNOL 300@12 135kts RDD PDX KSEA", "4:33:24", ""},
	{"SJC to SEA #2", "KSJC SJC V334 SAC V23 BTG V495 SEA KSEA", "KSJC SJC SUNOL ALTAM OAKEY VISTO SAC CAPTO EYPOF GRIME YUBBA GRIDD TALUM JINGO GONGS RBL BEIRA TAYTO SHATA FOLDS FJS ZUNAS LEANN TALEM LIPWO OED UZEHE BROKN MOURN CURTI SAGIN EUG ALFOR SHEDD MAGOT TURNO EMADE GNNET RAWER CANBY OSWEG BTG OKARE TOUTL ALDER CIDUG SEA KSEA", "4:23:27", ""},
	{"Roseburg to San Jose", "KRBG RBG KOLER V495 FJS V23 RBL SUNOL KSJC", "KRBG RBG KOLER MERLI PAPLE BAYTS FJS FOLDS SHATA TAYTO BEIRA RBL SUNOL KSJC", "2:33:19", ""},
	{"Stockton to Hawthorne 1", "KSCK MOD V113 PXN V107 AVE V137 GMN V23 LAX KHHR", "KSCK MOD PATYY PXN CITIE AVE TAFTO GMN CASTA TWINE CHATY LAX KHHR", "2:02:15", ""},
	{"Stockton to Hawthorne 2", "ksck patyy v113 rom v485  exert v25 lax khhr", "KSCK PATYY ROM EXERT LAX KHHR", "2:05:38", ""},
	{"Austin Exec to Beaumont 1", "KEDC HOOKK V306 TNV V574 IAH V222 SHINA KBPT", "KEDC HOOKK ILEXY JAYJO BLUBL COUTH TNV IAH COSBI TRIOS BDDRO FALSE SHINA KBPT", "1:20:01", ""},
	{"Savannah to Daytona Beach", "KSAV KELER V437 COKES KDAB", "KSAV KELER CATHY STARY HOTAR SUBER JETSO COBOK COKES KDAB", "1:14:55", ""},
	{"Roswell, NM to Longview, TX", "KROW Climb|9500|6:00 070@14 HOB V68 PIZON 050@16 V16 ABI V62 JEN V94 OTTIF KGGG", "KROW Climb|9500|6:00 70@14 HOB ZUSDA GECKE ANEEL PIZON 50@16 ABI FLECK GEENI CADES ZOSKU SICUM JEN CELTC ACUFF CQY SWANI SNOWE CAPTI OTTIF KGGG", "3:58:24", ""},
	{"Bakersfield to Santa Rosa 7", "KBFL EHF V23 LIN CCR CROIT SGD KSTS", "KBFL EHF DELNO PONDD PIXEY LATON FRAME CZQ OXVEV BEREN LAPOW UYOKA EBTUW TURLO NEBBY AWALI HONEZ WRAPS LIN CCR CROIT SGD KSTS", "1:59:11", ""},
	{"Great Falls to Boeing King Field 1", "KGTF GTF V120 MLP V2 GEG V120 NORMY KBFI", "KGTF GTF SHIMY CHARL HANIM EDOBE MLP HILIE HIPRR ROPES GEG EPAFY OWOSE WIPES EPH OZALI EAT CASHS CUNUR WINIM FITGA NORMY KBFI", "3:08:44", ""},
}

func loadFaaWaypoints() map[string]waypoint {
	m := make(map[string]waypoint, 256)
	for _, rec := range strings.Split(faaWaypointsSrc, ";") {
		c1 := strings.IndexByte(rec, ',')
		c2 := strings.IndexByte(rec[c1+1:], ',') + c1 + 1
		name := rec[:c1]
		lat := parseFloat(rec[c1+1 : c2])
		lon := parseFloat(rec[c2+1:])
		m[name] = waypoint{name: name, lat: lat, lon: lon}
	}
	return m
}

func loadFaaAirways() map[string][]string {
	m := make(map[string][]string, 24)
	for _, rec := range strings.Split(faaAirwaysSrc, ";") {
		col := strings.IndexByte(rec, ':')
		m[rec[:col]] = strings.Split(rec[col+1:], ",")
	}
	return m
}

func setupUserWaypoints() map[string]waypoint {
	m := make(map[string]waypoint, len(userWpSpecs))
	for _, s := range userWpSpecs {
		m[strings.ToUpper(s.name)] = waypoint{
			name: s.name,
			lat:  decimalLatitude(s.lat),
			lon:  decimalLongitude(s.lon),
		}
	}
	return m
}

func lookupWp(userWps, faaWps map[string]waypoint, key string) (waypoint, bool) {
	if wp, ok := userWps[key]; ok {
		return wp, true
	}
	wp, ok := faaWps[key]
	return wp, ok
}

func indexOfStr(xs []string, target string) int {
	for i, x := range xs {
		if x == target {
			return i
		}
	}
	return -1
}

type planRunner struct {
	faaWps  map[string]waypoint
	airways map[string][]string
	legs    []leg
	toks    []string
	sb      strings.Builder
}

func (pr *planRunner) executePlan(userWps map[string]waypoint, spec *planSpec) (int, int, float64, int) {
	legs := pr.legs[:0]
	defaultWindDir := 0
	defaultWindSpeed := 0
	tasOverride := 0
	var startLoc geoLocation
	hasStartLoc := false

	appendLeg := func(l leg) {
		if setsLocFromPrev(l.kind) && len(legs) > 0 {
			l.location = legs[len(legs)-1].location
		}
		if tasOverride != 0 {
			l.trueAirspeed = tasOverride
			tasOverride = 0
		}
		if defaultWindSpeed != 0 {
			l.windDir = defaultWindDir
			l.windSpeed = defaultWindSpeed
		}
		if l.kind == 1 {
			startLoc = l.location
			hasStartLoc = true
		}
		legs = append(legs, l)
	}

	resolveToken := func(tok string) {
		if m := windModRe.FindStringSubmatchIndex(tok); m != nil {
			defaultWindDir = parseUint(tok[m[2]:m[3]]) % 360
			defaultWindSpeed = parseUint(tok[m[4]:m[5]])
			return
		}
		if m := tasModRe.FindStringSubmatchIndex(tok); m != nil {
			tasOverride = parseUint(tok[m[2]:m[3]])
			return
		}
		if m := taxiRe.FindStringSubmatchIndex(tok); m != nil {
			l := makeLeg(3, "", geoLocation{-1, -1}, 0)
			tStr := "5:00"
			if m[2] >= 0 {
				tStr = tok[m[2]:m[3]]
			}
			l.ete = parseTimeSec(tStr)
			l.hasEte = true
			appendLeg(l)
			return
		}
		if m := runupRe.FindStringSubmatchIndex(tok); m != nil {
			l := makeLeg(4, "", geoLocation{-1, -1}, 1)
			tStr := "30"
			if m[2] >= 0 {
				tStr = tok[m[2]:m[3]]
			}
			l.ete = parseTimeSec(tStr)
			l.hasEte = true
			appendLeg(l)
			return
		}
		if m := takeoffRe.FindStringSubmatchIndex(tok); m != nil {
			if !hasStartLoc {
				return
			}
			brg := 0
			if m[4] >= 0 {
				brg = parseUint(tok[m[4]:m[5]]) % 360
			}
			dist := 0.0
			if m[6] >= 0 {
				dist = parseFloat(tok[m[6]:m[7]])
			}
			loc := startLoc
			if dist > 0.0 {
				loc = locationFrom(startLoc, float64(brg), dist)
			}
			l := makeLeg(5, "", loc, 2)
			tStr := "2:00"
			if m[2] >= 0 {
				tStr = tok[m[2]:m[3]]
			}
			l.ete = parseTimeSec(tStr)
			l.hasEte = true
			l.takeoffBearing = brg
			l.takeoffDist = dist
			appendLeg(l)
			return
		}
		if m := climbRe.FindStringSubmatchIndex(tok); m != nil {
			alt := parseUint(tok[m[2]:m[3]])
			sec := parseTimeSec(tok[m[4]:m[5]])
			l := makeLeg(6, tok[m[2]:m[3]]+`"`, geoLocation{0, 0}, 3)
			l.altitude = alt
			l.climbTime = sec
			l.ete = sec
			l.hasEte = true
			appendLeg(l)
			return
		}
		if m := patternRe.FindStringSubmatchIndex(tok); m != nil {
			l := makeLeg(7, "", geoLocation{0, 0}, 5)
			l.ete = parseTimeSec(tok[m[2]:m[3]])
			l.hasEte = true
			appendLeg(l)
			return
		}
		if m := turnRe.FindStringSubmatchIndex(tok); m != nil {
			kind := 8
			if tok[m[2]:m[3]] == "RIGHT" {
				kind = 9
			}
			l := makeLeg(kind, "", geoLocation{-1, -1}, 4)
			if m[4] >= 0 {
				l.extraTurns = parseUint(tok[m[4]:m[5]])
			}
			appendLeg(l)
			return
		}
		if m := rallyWithFixRe.FindStringSubmatchIndex(tok); m != nil {
			fix := tok[m[2]:m[3]]
			wp, ok := lookupWp(userWps, pr.faaWps, fix)
			if !ok {
				return
			}
			loc := geoLocation{lat: wp.lat, lon: wp.lon}
			if tok[m[4]:m[5]] == "START" {
				appendLeg(makeLeg(1, fix, loc, 0))
			} else {
				appendLeg(makeLeg(2, fix, loc, 4))
			}
			return
		}
		if wp, ok := lookupWp(userWps, pr.faaWps, tok); ok {
			appendLeg(makeLeg(0, wp.name, geoLocation{lat: wp.lat, lon: wp.lon}, 4))
		}
	}

	// Split spec.route on spaces, skipping empty segments
	toks := pr.toks[:0]
	route := spec.route
	for i := 0; i < len(route); {
		for i < len(route) && route[i] == ' ' {
			i++
		}
		start := i
		for i < len(route) && route[i] != ' ' {
			i++
		}
		if i > start {
			toks = append(toks, route[start:i])
		}
	}
	pr.toks = toks

	prior := ""
	for i := 0; i < len(toks); i++ {
		cur := strings.ToUpper(toks[i])
		var aw []string
		if i+1 < len(toks) {
			aw = pr.airways[cur]
		}
		if aw != nil {
			entryIdx := indexOfStr(aw, prior)
			exitIdx := indexOfStr(aw, toks[i+1])
			if entryIdx >= 0 && exitIdx >= 0 && entryIdx != exitIdx {
				stride := 1
				if entryIdx > exitIdx {
					stride = -1
				}
				for idx := entryIdx + stride; idx != exitIdx; idx += stride {
					resolveToken(aw[idx])
				}
			}
		} else {
			resolveToken(cur)
		}
		prior = cur
	}

	haveStart := false
	haveStop := false
	for i := range legs {
		l := &legs[i]
		if l.trueAirspeed == 0 {
			l.trueAirspeed = engineTas(l.engine)
		}
		l.fuelFlow = engineFuel(l.engine)
		updateForWind(l)
		if l.startFlightTiming {
			haveStart = true
		}
		if l.stopFlightTiming {
			haveStop = true
		}
	}
	if !haveStart && len(legs) > 0 {
		legs[0].startFlightTiming = true
	}
	if !haveStop && len(legs) > 0 {
		legs[len(legs)-1].stopFlightTiming = true
	}

	for i := 0; i < len(legs); i++ {
		cur := &legs[i]
		havePrev := i > 0
		var prev *leg
		if havePrev {
			prev = &legs[i-1]
		} else {
			prev = cur
			if !cur.hasEte {
				cur.ete = 0
				cur.hasEte = true
			}
		}
		if cur.kind == 6 && havePrev {
			cur.location = prev.location
		} else {
			updateDistAndBearing(cur, prev.location)
			updateForWind(cur)
			if havePrev && prev.kind == 6 {
				climbDist := prev.estGS * (float64(prev.climbTime) / 3600.0)
				if climbDist < cur.distance {
					climbStart := prev.location
					climbEnd := locationFrom(climbStart, float64(cur.course), climbDist)
					prev.location = climbEnd
					updateDistAndBearing(prev, climbStart)
					cur.hasEte = false
					cur.ete = 0
					updateDistAndBearing(cur, climbEnd)
				}
			} else if havePrev && (cur.kind == 8 || cur.kind == 9) && i+1 < len(legs) {
				next := &legs[i+1]
				isLeft := cur.kind == 8
				stdRadius := float64(cur.trueAirspeed) / 30.0 / twoPi
				deltaIn := 90
				deltaOut := -90
				if isLeft {
					deltaIn = -90
					deltaOut = 90
				}
				offInBrg := (360 + prev.course + deltaIn + 360) % 360
				if !prev.hasOrigLoc {
					prev.originalLocation = prev.location
					prev.hasOrigLoc = true
				}
				prevOrig := prev.originalLocation
				inboundLoc := locationFrom(prevOrig, float64(offInBrg), stdRadius)
				brgToNext := int(math.Round(bearingFrom(next.location, prevOrig)))
				offOutBrg := (brgToNext + deltaOut + 360) % 360
				outboundLoc := locationFrom(prevOrig, float64(offOutBrg), stdRadius)
				var rawTurn int
				if isLeft {
					rawTurn = 360 + brgToNext - prev.course
				} else {
					rawTurn = 360 + prev.course - brgToNext
				}
				turnAngle := (rawTurn + 360) % 360
				turnSec := int(math.Round(float64(turnAngle+360*cur.extraTurns) / 3.0))
				turnHours := float64(turnSec) / 3600.0
				cur.ete = turnSec
				cur.hasEte = true
				cur.estFuel = cur.fuelFlow * turnHours
				cur.location = outboundLoc
				cur.distance = float64(cur.trueAirspeed) * turnHours
				prev.location = inboundLoc
				if i >= 2 {
					prev.hasEte = false
					prev.ete = 0
					updateDistAndBearing(prev, legs[i-2].location)
				}
			}
		}
	}

	for i := len(legs) - 1; i >= 0; i-- {
		cur := &legs[i]
		nextDist := 0.0
		nextTime := 0
		if i+1 < len(legs) {
			nextDist = legs[i+1].distanceRemaining
			nextTime = legs[i+1].estTimeRemaining
		}
		if cur.stopFlightTiming || nextTime != 0 {
			cur.distanceRemaining = nextDist + cur.distance
			cur.estTimeRemaining = nextTime + cur.ete
		} else {
			cur.estTimeRemaining = 0
		}
	}

	pr.sb.Reset()
	var numBuf [16]byte
	lastWindDir := 0
	lastWindSpd := 0
	for i := range legs {
		l := &legs[i]
		if i > 0 {
			pr.sb.WriteByte(' ')
		}
		if l.windDir != lastWindDir || l.windSpeed != lastWindSpd {
			if l.windSpeed != 0 {
				if l.windDir == 0 {
					pr.sb.WriteString("360")
				} else {
					pr.sb.Write(strconv.AppendInt(numBuf[:0], int64(l.windDir), 10))
				}
				pr.sb.WriteByte('@')
				pr.sb.Write(strconv.AppendInt(numBuf[:0], int64(l.windSpeed), 10))
			}
			pr.sb.WriteByte(' ')
			lastWindDir = l.windDir
			lastWindSpd = l.windSpeed
		}
		if l.trueAirspeed != engineTas(l.engine) {
			pr.sb.Write(strconv.AppendInt(numBuf[:0], int64(l.trueAirspeed), 10))
			pr.sb.WriteString("kts ")
		}
		appendLegFixName(&pr.sb, l)
	}
	resolved := pr.sb.String()

	totalSec := 0
	totalDist := 0.0
	if len(legs) > 0 {
		totalSec = legs[0].estTimeRemaining
		totalDist = legs[0].distanceRemaining
	}
	gateSec := 0
	for i := range legs {
		if legs[i].startFlightTiming {
			gateSec = legs[i].estTimeRemaining
		}
	}

	routeOk := resolved == spec.expectedRoute
	totalOk := formatTime(totalSec) == spec.expectedTotal
	gateOk := spec.expectedGate == "" || formatTime(gateSec) == spec.expectedGate
	passed := 0
	if routeOk && totalOk && gateOk {
		passed = 1
	}

	pr.legs = legs
	return len(legs), totalSec, totalDist, passed
}

func main() {
	pr := &planRunner{
		faaWps:  loadFaaWaypoints(),
		airways: loadFaaAirways(),
		legs:    make([]leg, 0, 64),
		toks:    make([]string, 0, 32),
	}
	pr.sb.Grow(512)

	passed := 0
	totalLegs := 0
	totalSec := 0
	totalDist := 0.0

	for iter := 0; iter < 90; iter++ {
		userWps := setupUserWaypoints()
		for i := range planSpecs {
			nLegs, sec, dist, ok := pr.executePlan(userWps, &planSpecs[i])
			passed += ok
			totalLegs += nLegs
			totalSec += sec
			totalDist += dist
		}
	}

	fmt.Printf("%d %d %d %.2f\n", passed, totalLegs, totalSec, totalDist)
}
