// Aviation flight-plan & airway route planner (JetStream 3.0 / RexBench FlightPlanner).
// Faithfully ports coordinate/time/modifier regex parsing, FAA waypoint/airway Dict lookups,
// Haversine great-circle distance & true-course bearing, wind correction, climb/turn geometry,
// and forward/backward multi-leg time/distance/fuel execution over 21 real FAA routes.

const earthRadius = 3440.0;
const pi = 3.141592653589793;
const twoPi = pi * 2.0;

const toRadians = (deg: number): number => deg * pi / 180.0;
const toDegrees = (rad: number): number => rad * 180.0 / pi;
const fmod360 = (deg: number): number => deg - (deg / 360.0).floor() * 360.0;
const roundInt = (x: number): Int => x.round().toInt().orElse(0);

// Regexes for coordinates, times, leg modifiers, and rally legs
const latRe = regex("^(?<hem>[NSns-])?(?<deg>\\d{1,2})(?: (?<min>[0-5]?\\d\\.\\d{0,3})'?|(?<frac>\\.\\d{0,6}))?$");
const lonRe = regex("^(?<hem>[EWew-])?(?<deg>\\d{1,3})(?: (?<min>[0-5]?\\d\\.\\d{0,3})|(?<frac>\\.\\d{0,6}))?$");
const timeRe = regex("^(?<p1>\\d{1,2})(?::(?<p2>\\d{2}))?(?::(?<p3>\\d{2}))?$");
const windModRe = regex("^(?<dir>\\d{1,3})@(?<spd>\\d{1,3})$");
const tasModRe = regex("^(?<tas>\\d{1,3})KTS$");
const rallyWithFixRe = regex("^(?<fix>[0-9A-Z.]{3,16})\\|(?<kind>START|TIMING)$");
const taxiRe = regex("^TAXI(?:\\|(?<t>[0-9:]+))?$");
const runupRe = regex("^RUNUP(?:\\|(?<t>[0-9:]+))?$");
const takeoffRe = regex("^TAKEOFF(?:\\|(?<t>[0-9:]+))?(?:\\|(?<brg>\\d{1,3})@(?<dist>\\d{1,2}(?:\\.\\d{1,4})?))?$");
const climbRe = regex("^CLIMB\\|(?<alt>\\d{3,5})\\|(?<t>[0-9:]+)$");
const patternRe = regex("^PATTERN\\|(?<t>[0-9:]+)$");
const turnRe = regex("^(?<dir>LEFT|RIGHT)(?:\\|\\+(?<extra>\\d))?$");

const parseNum = (s: string): number => match(s.parseFloat(), { some: (f) => f.value, none: () => 0.0 });
const parseFrac = (s: string): number => parseNum("0" + s);

const decimalLatitude = (s: string): number =>
  match(latRe.parse(s), {
    none: () => 0.0,
    some: (m) => {
      const hem = m.value.hem.orElse("");
      const sign = hem === "S" || hem === "s" || hem === "-" ? 0.0 - 1.0 : 1.0;
      const deg = m.value.deg;
      const base = deg.toFloat();
      const extra =
        deg === 90
          ? 0.0
          : match(m.value.min, {
              some: (mv) => parseNum(mv.value) / 60.0,
              none: () =>
                match(m.value.frac, {
                  some: (fv) => parseFrac(fv.value),
                  none: () => 0.0,
                }),
            });
      return (base + extra) * sign;
    },
  });

const decimalLongitude = (s: string): number =>
  match(lonRe.parse(s), {
    none: () => 0.0,
    some: (m) => {
      const hem = m.value.hem.orElse("");
      const sign = hem === "W" || hem === "w" || hem === "-" ? 0.0 - 1.0 : 1.0;
      const deg = m.value.deg;
      const base = deg.toFloat();
      const extra =
        deg === 180
          ? 0.0
          : match(m.value.min, {
              some: (mv) => parseNum(mv.value) / 60.0,
              none: () =>
                match(m.value.frac, {
                  some: (fv) => parseFrac(fv.value),
                  none: () => 0.0,
                }),
            });
      return (base + extra) * sign;
    },
  });

const parseTimeSec = (s: string): Int =>
  match(timeRe.parse(s), {
    none: () => 0,
    some: (m) =>
      match(m.value.p3, {
        some: (sec) => (m.value.p1 * 60 + m.value.p2.orElse(0)) * 60 + sec.value,
        none: () =>
          match(m.value.p2, {
            some: (sec) => m.value.p1 * 60 + sec.value,
            none: () => m.value.p1,
          }),
      }),
  });

const formatTime = (totalSec: Int): string => {
  const neg = totalSec < 0;
  const absSec = neg ? 0 - totalSec : totalSec;
  const sec = absSec % 60;
  const totalMin = absSec / 60;
  const hrs = totalMin / 60;
  const mins = totalMin % 60;
  const prefix = neg ? "-" : "";
  const hPart = hrs > 0 ? `${hrs.show()}:` : "";
  const mPad = hrs > 0 && mins < 10 ? "0" : "";
  const sPad = sec < 10 ? "0" : "";
  return `${prefix}${hPart}${mPad}${mins.show()}:${sPad}${sec.show()}`;
};

type GeoLocation = { readonly lat: number; readonly lon: number };
type Waypoint = { readonly name: string; readonly lat: number; readonly lon: number };

const zeroLoc: GeoLocation = { lat: 0.0, lon: 0.0 };

const distanceTo = (a: GeoLocation, b: GeoLocation): number => {
  const dLat = toRadians(b.lat - a.lat);
  const dLon = toRadians(b.lon - a.lon);
  const sLat = (dLat / 2.0).sin();
  const sLon = (dLon / 2.0).sin();
  const h = sLat * sLat + toRadians(a.lat).cos() * toRadians(b.lat).cos() * sLon * sLon;
  const c = 2.0 * h.sqrt().atan2((1.0 - h).sqrt());
  return earthRadius * c;
};

const bearingFrom = (dest: GeoLocation, origin: GeoLocation): number => {
  const dLon = toRadians(dest.lon - origin.lon);
  const destLat = toRadians(dest.lat);
  const origLat = toRadians(origin.lat);
  const y = dLon.sin() * destLat.cos();
  const x = origLat.cos() * destLat.sin() - origLat.sin() * destLat.cos() * dLon.cos();
  return fmod360(toDegrees(y.atan2(x)) + 720.0);
};

const locationFrom = (origin: GeoLocation, bearing: number, dist: number): GeoLocation => {
  const brgRad = toRadians(bearing);
  const origLat = toRadians(origin.lat);
  const angDist = dist / earthRadius;
  const latRad = (origLat.sin() * angDist.cos() + origLat.cos() * angDist.sin() * brgRad.cos()).asin();
  const lonRad =
    toRadians(origin.lon) +
    (brgRad.sin() * angDist.sin() * origLat.cos()).atan2(angDist.cos() - origLat.sin() * latRad.sin());
  return { lat: toDegrees(latRad), lon: toDegrees(lonRad) };
};

// Engine configurations (exact FlightPlanner constants)
// 0=Taxi, 1=Runup, 2=Takeoff, 3=Climb, 4=Cruise, 5=Pattern
const engineFuel = (eng: Int): number =>
  eng === 0 ? 2.0 : eng === 1 ? 8.0 : eng === 2 ? 27.0 : eng === 3 ? 22.0 : eng === 4 ? 15.0 : 11.0;

const engineTas = (eng: Int): Int =>
  eng === 0 ? 0 : eng === 1 ? 0 : eng === 2 ? 105 : eng === 3 ? 125 : eng === 4 ? 142 : 95;

// Leg kinds: 0=Normal, 1=Start, 2=Timing, 3=Taxi, 4=Runup, 5=Takeoff, 6=Climb, 7=Pattern, 8=Left, 9=Right
type Leg = {
  readonly kind: Int;
  readonly fix: string;
  readonly location: GeoLocation;
  readonly originalLocation: Option<GeoLocation>;
  readonly course: Int;
  readonly distance: number;
  readonly trueAirspeed: Int;
  readonly windDir: Int;
  readonly windSpeed: Int;
  readonly heading: Int;
  readonly estGS: number;
  readonly startFlightTiming: boolean;
  readonly stopFlightTiming: boolean;
  readonly engine: Int;
  readonly fuelFlow: number;
  readonly distanceRemaining: number;
  readonly ete: Option<Int>;
  readonly estTimeRemaining: Int;
  readonly estFuel: number;
  readonly altitude: Int;
  readonly climbTime: Int;
  readonly extraTurns: Int;
  readonly takeoffBearing: Int;
  readonly takeoffDist: number;
};

const makeLeg = (kind: Int, fix: string, loc: GeoLocation, engine: Int): Leg => ({
  kind: kind,
  fix: fix,
  location: loc,
  originalLocation: none<GeoLocation>(),
  course: 0,
  distance: 0.0,
  trueAirspeed: 0,
  windDir: 0,
  windSpeed: 0,
  heading: 0,
  estGS: 0.0,
  startFlightTiming: kind === 5,
  stopFlightTiming: kind === 2,
  engine: engine,
  fuelFlow: 0.0,
  distanceRemaining: 0.0,
  ete: none<Int>(),
  estTimeRemaining: 0,
  estFuel: 0.0,
  altitude: 0,
  climbTime: 0,
  extraTurns: 0,
  takeoffBearing: 0,
  takeoffDist: 0.0,
});

const legFixName = (leg: Leg): string =>
  leg.kind === 0
    ? leg.fix
    : leg.kind === 1
      ? `${leg.fix}|Start`
      : leg.kind === 2
        ? `${leg.fix}|Timing`
        : leg.kind === 3
          ? `Taxi|${formatTime(leg.ete.orElse(0))}`
          : leg.kind === 4
            ? `Runup|${formatTime(leg.ete.orElse(0))}`
            : leg.kind === 5
              ? `Takeoff${leg.ete.orElse(120) !== 120 ? "|" + formatTime(leg.ete.orElse(120)) : ""}${leg.takeoffDist > 0.0 ? "|" + leg.takeoffBearing.show() + "@" + leg.takeoffDist.toFixed(1) : ""}`
              : leg.kind === 6
                ? `Climb|${leg.altitude.show()}|${formatTime(leg.ete.orElse(0))}`
                : leg.kind === 7
                  ? `Pattern|${formatTime(leg.ete.orElse(0))}`
                  : leg.kind === 8
                    ? `Left${leg.extraTurns > 0 ? "|+" + leg.extraTurns.show() : ""}`
                    : `Right${leg.extraTurns > 0 ? "|+" + leg.extraTurns.show() : ""}`;

const setsLocFromPrev = (kind: Int): boolean =>
  kind === 3 || kind === 4 || kind === 6 || kind === 7;

const updateDistAndBearing = (leg: Leg, otherLoc: GeoLocation): Leg => {
  const dist = distanceTo(leg.location, otherLoc);
  const course = roundInt(bearingFrom(leg.location, otherLoc));
  const nextEte = match(leg.ete, {
    some: (v) => some(v.value),
    none: () => (leg.estGS !== 0.0 ? some(roundInt(dist * 3600.0 / leg.estGS)) : none<Int>()),
  });
  const sec = nextEte.orElse(0);
  const nextFuel = sec !== 0 ? leg.fuelFlow * (sec.toFloat() / 3600.0) : leg.estFuel;
  return {
    kind: leg.kind,
    fix: leg.fix,
    location: leg.location,
    originalLocation: leg.originalLocation,
    course: course,
    distance: dist,
    trueAirspeed: leg.trueAirspeed,
    windDir: leg.windDir,
    windSpeed: leg.windSpeed,
    heading: leg.heading,
    estGS: leg.estGS,
    startFlightTiming: leg.startFlightTiming,
    stopFlightTiming: leg.stopFlightTiming,
    engine: leg.engine,
    fuelFlow: leg.fuelFlow,
    distanceRemaining: leg.distanceRemaining,
    ete: nextEte,
    estTimeRemaining: leg.estTimeRemaining,
    estFuel: nextFuel,
    altitude: leg.altitude,
    climbTime: leg.climbTime,
    extraTurns: leg.extraTurns,
    takeoffBearing: leg.takeoffBearing,
    takeoffDist: leg.takeoffDist,
  };
};

const updateForWind = (leg: Leg): Leg => {
  const tas = leg.trueAirspeed.toFloat();
  const ws = leg.windSpeed.toFloat();
  return leg.windSpeed === 0 || leg.trueAirspeed === 0
    ? {
        kind: leg.kind,
        fix: leg.fix,
        location: leg.location,
        originalLocation: leg.originalLocation,
        course: leg.course,
        distance: leg.distance,
        trueAirspeed: leg.trueAirspeed,
        windDir: leg.windDir,
        windSpeed: leg.windSpeed,
        heading: leg.course,
        estGS: tas,
        startFlightTiming: leg.startFlightTiming,
        stopFlightTiming: leg.stopFlightTiming,
        engine: leg.engine,
        fuelFlow: leg.fuelFlow,
        distanceRemaining: leg.distanceRemaining,
        ete: leg.ete,
        estTimeRemaining: leg.estTimeRemaining,
        estFuel: leg.estFuel,
        altitude: leg.altitude,
        climbTime: leg.climbTime,
        extraTurns: leg.extraTurns,
        takeoffBearing: leg.takeoffBearing,
        takeoffDist: leg.takeoffDist,
      }
    : updateForWindNonZero(leg, tas, ws);
};

const updateForWindNonZero = (leg: Leg, tas: number, ws: number): Leg => {
  const wRad = toRadians(leg.windDir.toFloat());
  const cRad = toRadians(leg.course.toFloat());
  const swc = (ws / tas) * (wRad - cRad).sin();
  const rawHeading = cRad + swc.asin();
  const h1 = rawHeading < 0.0 ? rawHeading + twoPi : rawHeading;
  const h2 = h1 > twoPi ? h1 - twoPi : h1;
  const gs = tas * (1.0 - swc * swc).sqrt() - ws * (wRad - cRad).cos();
  return swc.abs() > 1.0 || gs < 0.0
    ? leg
    : {
        kind: leg.kind,
        fix: leg.fix,
        location: leg.location,
        originalLocation: leg.originalLocation,
        course: leg.course,
        distance: leg.distance,
        trueAirspeed: leg.trueAirspeed,
        windDir: leg.windDir,
        windSpeed: leg.windSpeed,
        heading: roundInt(toDegrees(h2)),
        estGS: gs,
        startFlightTiming: leg.startFlightTiming,
        stopFlightTiming: leg.stopFlightTiming,
        engine: leg.engine,
        fuelFlow: leg.fuelFlow,
        distanceRemaining: leg.distanceRemaining,
        ete: leg.ete,
        estTimeRemaining: leg.estTimeRemaining,
        estFuel: leg.estFuel,
        altitude: leg.altitude,
        climbTime: leg.climbTime,
        extraTurns: leg.extraTurns,
        takeoffBearing: leg.takeoffBearing,
        takeoffDist: leg.takeoffDist,
      };
};

const withLoc = (leg: Leg, loc: GeoLocation): Leg => ({
  kind: leg.kind,
  fix: leg.fix,
  location: loc,
  originalLocation: leg.originalLocation,
  course: leg.course,
  distance: leg.distance,
  trueAirspeed: leg.trueAirspeed,
  windDir: leg.windDir,
  windSpeed: leg.windSpeed,
  heading: leg.heading,
  estGS: leg.estGS,
  startFlightTiming: leg.startFlightTiming,
  stopFlightTiming: leg.stopFlightTiming,
  engine: leg.engine,
  fuelFlow: leg.fuelFlow,
  distanceRemaining: leg.distanceRemaining,
  ete: leg.ete,
  estTimeRemaining: leg.estTimeRemaining,
  estFuel: leg.estFuel,
  altitude: leg.altitude,
  climbTime: leg.climbTime,
  extraTurns: leg.extraTurns,
  takeoffBearing: leg.takeoffBearing,
  takeoffDist: leg.takeoffDist,
});

const withEte = (leg: Leg, ete: Option<Int>): Leg => ({
  kind: leg.kind,
  fix: leg.fix,
  location: leg.location,
  originalLocation: leg.originalLocation,
  course: leg.course,
  distance: leg.distance,
  trueAirspeed: leg.trueAirspeed,
  windDir: leg.windDir,
  windSpeed: leg.windSpeed,
  heading: leg.heading,
  estGS: leg.estGS,
  startFlightTiming: leg.startFlightTiming,
  stopFlightTiming: leg.stopFlightTiming,
  engine: leg.engine,
  fuelFlow: leg.fuelFlow,
  distanceRemaining: leg.distanceRemaining,
  ete: ete,
  estTimeRemaining: leg.estTimeRemaining,
  estFuel: leg.estFuel,
  altitude: leg.altitude,
  climbTime: leg.climbTime,
  extraTurns: leg.extraTurns,
  takeoffBearing: leg.takeoffBearing,
  takeoffDist: leg.takeoffDist,
});

// Parsing route tokens into legs
type ParseState = {
  readonly legs: List<Leg>;
  readonly defaultWindDir: Int;
  readonly defaultWindSpeed: Int;
  readonly tasOverride: Int;
  readonly startLoc: Option<GeoLocation>;
};

const appendLeg = (st: ParseState, rawLeg: Leg): ParseState => {
  const prevLoc = st.legs.len() > 0 ? st.legs.at(st.legs.len() - 1).location : rawLeg.location;
  const loc = setsLocFromPrev(rawLeg.kind) && st.legs.len() > 0 ? prevLoc : rawLeg.location;
  const tas = st.tasOverride !== 0 ? st.tasOverride : rawLeg.trueAirspeed;
  const wDir = st.defaultWindSpeed !== 0 ? st.defaultWindDir : rawLeg.windDir;
  const wSpd = st.defaultWindSpeed !== 0 ? st.defaultWindSpeed : rawLeg.windSpeed;
  const leg: Leg = {
    kind: rawLeg.kind,
    fix: rawLeg.fix,
    location: loc,
    originalLocation: rawLeg.originalLocation,
    course: rawLeg.course,
    distance: rawLeg.distance,
    trueAirspeed: tas,
    windDir: wDir,
    windSpeed: wSpd,
    heading: rawLeg.heading,
    estGS: rawLeg.estGS,
    startFlightTiming: rawLeg.startFlightTiming,
    stopFlightTiming: rawLeg.stopFlightTiming,
    engine: rawLeg.engine,
    fuelFlow: rawLeg.fuelFlow,
    distanceRemaining: rawLeg.distanceRemaining,
    ete: rawLeg.ete,
    estTimeRemaining: rawLeg.estTimeRemaining,
    estFuel: rawLeg.estFuel,
    altitude: rawLeg.altitude,
    climbTime: rawLeg.climbTime,
    extraTurns: rawLeg.extraTurns,
    takeoffBearing: rawLeg.takeoffBearing,
    takeoffDist: rawLeg.takeoffDist,
  };
  return {
    legs: st.legs.append(leg),
    defaultWindDir: st.defaultWindDir,
    defaultWindSpeed: st.defaultWindSpeed,
    tasOverride: 0,
    startLoc: rawLeg.kind === 1 ? some(rawLeg.location) : st.startLoc,
  };
};

const makeClimbLeg = (alt: Int, sec: Int): Leg => ({
  kind: 6,
  fix: `${alt.show()}"`,
  location: zeroLoc,
  originalLocation: none<GeoLocation>(),
  course: 0,
  distance: 0.0,
  trueAirspeed: 0,
  windDir: 0,
  windSpeed: 0,
  heading: 0,
  estGS: 0.0,
  startFlightTiming: false,
  stopFlightTiming: false,
  engine: 3,
  fuelFlow: 0.0,
  distanceRemaining: 0.0,
  ete: some(sec),
  estTimeRemaining: 0,
  estFuel: 0.0,
  altitude: alt,
  climbTime: sec,
  extraTurns: 0,
  takeoffBearing: 0,
  takeoffDist: 0.0,
});

const makeTurnLeg = (isRight: boolean, extra: Int): Leg => ({
  kind: isRight ? 9 : 8,
  fix: "",
  location: { lat: 0.0 - 1.0, lon: 0.0 - 1.0 },
  originalLocation: none<GeoLocation>(),
  course: 0,
  distance: 0.0,
  trueAirspeed: 0,
  windDir: 0,
  windSpeed: 0,
  heading: 0,
  estGS: 0.0,
  startFlightTiming: false,
  stopFlightTiming: false,
  engine: 4,
  fuelFlow: 0.0,
  distanceRemaining: 0.0,
  ete: none<Int>(),
  estTimeRemaining: 0,
  estFuel: 0.0,
  altitude: 0,
  climbTime: 0,
  extraTurns: extra,
  takeoffBearing: 0,
  takeoffDist: 0.0,
});

const makeTakeoffLeg = (st: ParseState, timeStr: string, brgOpt: Option<Int>, distOpt: Option<string>): Leg => {
  const startLoc = st.startLoc.orElse(zeroLoc);
  const brg = brgOpt.map((b) => b % 360).orElse(0);
  const dist = distOpt.map(parseNum).orElse(0.0);
  const endLoc = dist > 0.0 ? locationFrom(startLoc, brg.toFloat(), dist) : startLoc;
  return {
    kind: 5,
    fix: "",
    location: endLoc,
    originalLocation: none<GeoLocation>(),
    course: 0,
    distance: 0.0,
    trueAirspeed: 0,
    windDir: 0,
    windSpeed: 0,
    heading: 0,
    estGS: 0.0,
    startFlightTiming: true,
    stopFlightTiming: false,
    engine: 2,
    fuelFlow: 0.0,
    distanceRemaining: 0.0,
    ete: some(parseTimeSec(timeStr)),
    estTimeRemaining: 0,
    estFuel: 0.0,
    altitude: 0,
    climbTime: 0,
    extraTurns: 0,
    takeoffBearing: brg,
    takeoffDist: dist,
  };
};

const tryRallyNoFix = (tok: string, st: ParseState): Option<Leg> =>
  match(taxiRe.parse(tok), {
    some: (m) => some(withEte(makeLeg(3, "", { lat: 0.0 - 1.0, lon: 0.0 - 1.0 }, 0), some(parseTimeSec(m.value.t.orElse("5:00"))))),
    none: () =>
      match(runupRe.parse(tok), {
        some: (m) => some(withEte(makeLeg(4, "", { lat: 0.0 - 1.0, lon: 0.0 - 1.0 }, 1), some(parseTimeSec(m.value.t.orElse("30"))))),
        none: () =>
          match(takeoffRe.parse(tok), {
            some: (m) =>
              match(st.startLoc, {
                some: () => some(makeTakeoffLeg(st, m.value.t.orElse("2:00"), m.value.brg, m.value.dist)),
                none: () => none<Leg>(),
              }),
            none: () =>
              match(climbRe.parse(tok), {
                some: (m) => some(makeClimbLeg(m.value.alt, parseTimeSec(m.value.t))),
                none: () =>
                  match(patternRe.parse(tok), {
                    some: (m) => some(withEte(makeLeg(7, "", zeroLoc, 5), some(parseTimeSec(m.value.t)))),
                    none: () =>
                      match(turnRe.parse(tok), {
                        some: (m) => some(makeTurnLeg(m.value.dir === "RIGHT", m.value.extra.orElse(0))),
                        none: () => none<Leg>(),
                      }),
                  }),
              }),
          }),
      }),
  });

const lookupWp = (
  userWps: Dict<string, Waypoint>,
  faaWps: Dict<string, Waypoint>,
  key: string,
): Option<Waypoint> =>
  match(userWps.get(key), {
    some: (w) => some(w.value),
    none: () => faaWps.get(key),
  });

const resolveWaypointToken = (
  userWps: Dict<string, Waypoint>,
  faaWps: Dict<string, Waypoint>,
  tok: string,
  st: ParseState,
): ParseState =>
  match(windModRe.parse(tok), {
    some: (m) => ({
      legs: st.legs,
      defaultWindDir: m.value.dir % 360,
      defaultWindSpeed: m.value.spd,
      tasOverride: st.tasOverride,
      startLoc: st.startLoc,
    }),
    none: () =>
      match(tasModRe.parse(tok), {
        some: (m) => ({
          legs: st.legs,
          defaultWindDir: st.defaultWindDir,
          defaultWindSpeed: st.defaultWindSpeed,
          tasOverride: m.value.tas,
          startLoc: st.startLoc,
        }),
        none: () =>
          match(tryRallyNoFix(tok, st), {
            some: (leg) => appendLeg(st, leg.value),
            none: () =>
              match(rallyWithFixRe.parse(tok), {
                some: (m) =>
                  match(lookupWp(userWps, faaWps, m.value.fix), {
                    none: () => st,
                    some: (wp) => {
                      const loc: GeoLocation = { lat: wp.value.lat, lon: wp.value.lon };
                      const leg =
                        m.value.kind === "START"
                          ? makeLeg(1, m.value.fix, loc, 0)
                          : makeLeg(2, m.value.fix, loc, 4);
                      return appendLeg(st, leg);
                    },
                  }),
                none: () =>
                  match(lookupWp(userWps, faaWps, tok), {
                    none: () => st,
                    some: (wp) => appendLeg(st, makeLeg(0, wp.value.name, { lat: wp.value.lat, lon: wp.value.lon }, 4)),
                  }),
              }),
          }),
      }),
  });

const indexOfFix = (fixes: List<string>, target: string, i: Int): Int =>
  i >= fixes.len() ? 0 - 1 : fixes.at(i) === target ? i : indexOfFix(fixes, target, i + 1);

const expandAirwayFixes = (
  userWps: Dict<string, Waypoint>,
  faaWps: Dict<string, Waypoint>,
  fixes: List<string>,
  idx: Int,
  exitIdx: Int,
  stride: Int,
  st: ParseState,
): ParseState =>
  idx === exitIdx
    ? st
    : expandAirwayFixes(
        userWps,
        faaWps,
        fixes,
        idx + stride,
        exitIdx,
        stride,
        resolveWaypointToken(userWps, faaWps, fixes.at(idx), st),
      );

const resolveAirwaySegment = (
  userWps: Dict<string, Waypoint>,
  faaWps: Dict<string, Waypoint>,
  fixes: List<string>,
  entryFix: string,
  exitFix: string,
  st: ParseState,
): ParseState => {
  const entryIdx = indexOfFix(fixes, entryFix, 0);
  const exitIdx = indexOfFix(fixes, exitFix, 0);
  const stride = entryIdx <= exitIdx ? 1 : 0 - 1;
  return entryIdx < 0 || exitIdx < 0 || entryIdx === exitIdx
    ? st
    : expandAirwayFixes(userWps, faaWps, fixes, entryIdx + stride, exitIdx, stride, st);
};

const parseRouteLoop = (
  userWps: Dict<string, Waypoint>,
  faaWps: Dict<string, Waypoint>,
  airways: Dict<string, List<string>>,
  tokens: List<string>,
  idx: Int,
  prior: string,
  st: ParseState,
): ParseState => {
  const raw = idx < tokens.len() ? tokens.at(idx) : "";
  const cur = raw.toUpperCase();
  const nextSt =
    idx >= tokens.len()
      ? st
      : idx + 1 < tokens.len()
        ? match(airways.get(cur), {
            some: (aw) => resolveAirwaySegment(userWps, faaWps, aw.value, prior, tokens.at(idx + 1), st),
            none: () => resolveWaypointToken(userWps, faaWps, cur, st),
          })
        : resolveWaypointToken(userWps, faaWps, cur, st);
  return idx >= tokens.len()
    ? st
    : parseRouteLoop(userWps, faaWps, airways, tokens, idx + 1, cur, nextSt);
};

const splitNonEmptySpaces = (s: string): List<string> =>
  s.split(" ").filter((t) => t.length() > 0);

// Pass 1: initialize airspeeds, fuel flows, wind, and default start/stop timing flags
const initLeg = (leg: Leg): Leg => {
  const tas = leg.trueAirspeed !== 0 ? leg.trueAirspeed : engineTas(leg.engine);
  const ff = engineFuel(leg.engine);
  return updateForWind({
    kind: leg.kind,
    fix: leg.fix,
    location: leg.location,
    originalLocation: leg.originalLocation,
    course: leg.course,
    distance: leg.distance,
    trueAirspeed: tas,
    windDir: leg.windDir,
    windSpeed: leg.windSpeed,
    heading: leg.heading,
    estGS: leg.estGS,
    startFlightTiming: leg.startFlightTiming,
    stopFlightTiming: leg.stopFlightTiming,
    engine: leg.engine,
    fuelFlow: ff,
    distanceRemaining: leg.distanceRemaining,
    ete: leg.ete,
    estTimeRemaining: leg.estTimeRemaining,
    estFuel: leg.estFuel,
    altitude: leg.altitude,
    climbTime: leg.climbTime,
    extraTurns: leg.extraTurns,
    takeoffBearing: leg.takeoffBearing,
    takeoffDist: leg.takeoffDist,
  });
};

const setStartFlag = (leg: Leg): Leg => ({
  kind: leg.kind,
  fix: leg.fix,
  location: leg.location,
  originalLocation: leg.originalLocation,
  course: leg.course,
  distance: leg.distance,
  trueAirspeed: leg.trueAirspeed,
  windDir: leg.windDir,
  windSpeed: leg.windSpeed,
  heading: leg.heading,
  estGS: leg.estGS,
  startFlightTiming: true,
  stopFlightTiming: leg.stopFlightTiming,
  engine: leg.engine,
  fuelFlow: leg.fuelFlow,
  distanceRemaining: leg.distanceRemaining,
  ete: leg.ete,
  estTimeRemaining: leg.estTimeRemaining,
  estFuel: leg.estFuel,
  altitude: leg.altitude,
  climbTime: leg.climbTime,
  extraTurns: leg.extraTurns,
  takeoffBearing: leg.takeoffBearing,
  takeoffDist: leg.takeoffDist,
});

const setStopFlag = (leg: Leg): Leg => ({
  kind: leg.kind,
  fix: leg.fix,
  location: leg.location,
  originalLocation: leg.originalLocation,
  course: leg.course,
  distance: leg.distance,
  trueAirspeed: leg.trueAirspeed,
  windDir: leg.windDir,
  windSpeed: leg.windSpeed,
  heading: leg.heading,
  estGS: leg.estGS,
  startFlightTiming: leg.startFlightTiming,
  stopFlightTiming: true,
  engine: leg.engine,
  fuelFlow: leg.fuelFlow,
  distanceRemaining: leg.distanceRemaining,
  ete: leg.ete,
  estTimeRemaining: leg.estTimeRemaining,
  estFuel: leg.estFuel,
  altitude: leg.altitude,
  climbTime: leg.climbTime,
  extraTurns: leg.extraTurns,
  takeoffBearing: leg.takeoffBearing,
  takeoffDist: leg.takeoffDist,
});

// Pass 2: forward geometry & timing pass (Climb + Left/Right standard-rate turns)
const applyTurnGeometry = (legs: List<Leg>, i: Int, cur: Leg, prev: Leg, next: Leg): List<Leg> => {
  const isLeft = cur.kind === 8;
  const stdCirc = cur.trueAirspeed.toFloat() / 30.0;
  const stdRadius = stdCirc / twoPi;
  const offInBrg = (360 + prev.course + (isLeft ? 0 - 90 : 90) + 360) % 360;
  const prevOrig = prev.originalLocation.orElse(prev.location);
  const inboundLoc = locationFrom(prevOrig, offInBrg.toFloat(), stdRadius);
  const brgToNext = roundInt(bearingFrom(next.location, prevOrig));
  const offOutBrg = (brgToNext + (isLeft ? 90 : 0 - 90) + 360) % 360;
  const outboundLoc = locationFrom(prevOrig, offOutBrg.toFloat(), stdRadius);
  const rawTurn = isLeft ? 360 + brgToNext - prev.course : 360 + prev.course - brgToNext;
  const turnAngle = (rawTurn + 360) % 360;
  const turnSec = roundInt((turnAngle + 360 * cur.extraTurns).toFloat() / 3.0);
  const turnHours = turnSec.toFloat() / 3600.0;
  const updatedCur: Leg = {
    kind: cur.kind,
    fix: cur.fix,
    location: outboundLoc,
    originalLocation: cur.originalLocation,
    course: cur.course,
    distance: cur.trueAirspeed.toFloat() * turnHours,
    trueAirspeed: cur.trueAirspeed,
    windDir: cur.windDir,
    windSpeed: cur.windSpeed,
    heading: cur.heading,
    estGS: cur.estGS,
    startFlightTiming: cur.startFlightTiming,
    stopFlightTiming: cur.stopFlightTiming,
    engine: cur.engine,
    fuelFlow: cur.fuelFlow,
    distanceRemaining: cur.distanceRemaining,
    ete: some(turnSec),
    estTimeRemaining: cur.estTimeRemaining,
    estFuel: cur.fuelFlow * turnHours,
    altitude: cur.altitude,
    climbTime: cur.climbTime,
    extraTurns: cur.extraTurns,
    takeoffBearing: cur.takeoffBearing,
    takeoffDist: cur.takeoffDist,
  };
  const prevBase: Leg = {
    kind: prev.kind,
    fix: prev.fix,
    location: inboundLoc,
    originalLocation: some(prevOrig),
    course: prev.course,
    distance: prev.distance,
    trueAirspeed: prev.trueAirspeed,
    windDir: prev.windDir,
    windSpeed: prev.windSpeed,
    heading: prev.heading,
    estGS: prev.estGS,
    startFlightTiming: prev.startFlightTiming,
    stopFlightTiming: prev.stopFlightTiming,
    engine: prev.engine,
    fuelFlow: prev.fuelFlow,
    distanceRemaining: prev.distanceRemaining,
    ete: i >= 2 ? none<Int>() : prev.ete,
    estTimeRemaining: prev.estTimeRemaining,
    estFuel: prev.estFuel,
    altitude: prev.altitude,
    climbTime: prev.climbTime,
    extraTurns: prev.extraTurns,
    takeoffBearing: prev.takeoffBearing,
    takeoffDist: prev.takeoffDist,
  };
  const updatedPrev = i >= 2 ? updateDistAndBearing(prevBase, legs.at(i - 2).location) : prevBase;
  return legs.set(i - 1, updatedPrev).set(i, updatedCur);
};

const applyClimbEnd = (legs: List<Leg>, i: Int, cur: Leg, prev: Leg, climbDist: number): List<Leg> => {
  const climbStart = prev.location;
  const climbEnd = locationFrom(climbStart, cur.course.toFloat(), climbDist);
  const updatedPrev = updateDistAndBearing(withLoc(prev, climbEnd), climbStart);
  const updatedCur = updateDistAndBearing(withEte(cur, none<Int>()), climbEnd);
  return legs.set(i - 1, updatedPrev).set(i, updatedCur);
};

const applyClimbGeometry = (legs: List<Leg>, i: Int, cur: Leg, prev: Leg): List<Leg> => {
  const climbDist = prev.estGS * (prev.climbTime.toFloat() / 3600.0);
  return climbDist < cur.distance
    ? applyClimbEnd(legs, i, cur, prev, climbDist)
    : legs.set(i, cur);
};

const forwardStep = (legs: List<Leg>, i: Int): List<Leg> => {
  const cur0 = legs.at(i);
  const havePrev = i > 0;
  const prev = havePrev ? legs.at(i - 1) : cur0;
  const cur1 = !havePrev && match(cur0.ete, { some: () => false, none: () => true }) ? withEte(cur0, some(0)) : cur0;
  return cur1.kind === 6 && havePrev
    ? legs.set(i, withLoc(cur1, prev.location))
    : forwardStepNonClimb(legs, i, updateForWind(updateDistAndBearing(cur1, prev.location)), prev, havePrev);
};

const forwardStepNonClimb = (
  legs: List<Leg>,
  i: Int,
  cur: Leg,
  prev: Leg,
  havePrev: boolean,
): List<Leg> =>
  havePrev && prev.kind === 6
    ? applyClimbGeometry(legs, i, cur, prev)
    : havePrev && (cur.kind === 8 || cur.kind === 9) && i + 1 < legs.len()
      ? applyTurnGeometry(legs, i, cur, prev, legs.at(i + 1))
      : legs.set(i, cur);

const updateForwardLoop = (legs: List<Leg>, i: Int): List<Leg> =>
  i >= legs.len() ? legs : updateForwardLoop(forwardStep(legs, i), i + 1);

// Pass 3: backward cumulative distance & time remaining
const updateBackwardLoop = (legs: List<Leg>, i: Int): List<Leg> => {
  const cur = i >= 0 ? legs.at(i) : makeLeg(0, "", zeroLoc, 4);
  const hasNext = i + 1 < legs.len();
  const nextDist = hasNext ? legs.at(i + 1).distanceRemaining : 0.0;
  const nextTime = hasNext ? legs.at(i + 1).estTimeRemaining : 0;
  const active = cur.stopFlightTiming || nextTime !== 0;
  const updated: Leg = {
    kind: cur.kind,
    fix: cur.fix,
    location: cur.location,
    originalLocation: cur.originalLocation,
    course: cur.course,
    distance: cur.distance,
    trueAirspeed: cur.trueAirspeed,
    windDir: cur.windDir,
    windSpeed: cur.windSpeed,
    heading: cur.heading,
    estGS: cur.estGS,
    startFlightTiming: cur.startFlightTiming,
    stopFlightTiming: cur.stopFlightTiming,
    engine: cur.engine,
    fuelFlow: cur.fuelFlow,
    distanceRemaining: active ? nextDist + cur.distance : cur.distanceRemaining,
    ete: cur.ete,
    estTimeRemaining: active ? nextTime + cur.ete.orElse(0) : 0,
    estFuel: cur.estFuel,
    altitude: cur.altitude,
    climbTime: cur.climbTime,
    extraTurns: cur.extraTurns,
    takeoffBearing: cur.takeoffBearing,
    takeoffDist: cur.takeoffDist,
  };
  return i < 0 ? legs : updateBackwardLoop(legs.set(i, updated), i - 1);
};

// Format resolved route string identically to FlightPlan.resolvedRoute()
const windToString = (dir: Int, spd: Int): string =>
  spd === 0 ? "" : `${dir === 0 ? "360" : dir.show()}@${spd.show()}`;

const formatRouteLoop = (
  legs: List<Leg>,
  i: Int,
  lastWindDir: Int,
  lastWindSpd: Int,
  acc: string,
): string => {
  const leg = i < legs.len() ? legs.at(i) : makeLeg(0, "", zeroLoc, 4);
  const sep = i > 0 ? " " : "";
  const windDiff = leg.windDir !== lastWindDir || leg.windSpeed !== lastWindSpd;
  const wPart = windDiff ? `${windToString(leg.windDir, leg.windSpeed)} ` : "";
  const tasPart = leg.trueAirspeed !== engineTas(leg.engine) ? `${leg.trueAirspeed.show()}kts ` : "";
  const nextAcc = `${acc}${sep}${wPart}${tasPart}${legFixName(leg)}`;
  return i >= legs.len()
    ? acc
    : formatRouteLoop(
        legs,
        i + 1,
        windDiff ? leg.windDir : lastWindDir,
        windDiff ? leg.windSpeed : lastWindSpd,
        nextAcc,
      );
};

// Embedded real FAA Waypoints (233 fixes), FAA Airways (19 airways), and User Waypoints
const faaWaypointsSrc =
  "09CL,39.1120635556,-121.055188583;0CN1,37.4521777778,-120.764758333" +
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
  ";ZUNAS,41.8594916667,-122.848436111;ZUSDA,32.5160916667,-103.057333333";

const faaAirwaysSrc =
  "V107:LAX,STABO,SMO,BAYST,SADDE,GUYBE,GINNA,FIM,PIRUE,REYES,DERBB,AVE,CITIE,PXN,CATHE,VINCO,MABRY,MISON,IMPLY,DECOT,OAK,COMMO,MICRA,PYE,BOARS" +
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
  ";V94:BLH,JAROZ,SODSE,VICKO,SADLL,GBN,POTER,TFD,TOTEC,CROME,ITEMM,DEPHE,SSO,KUNRE,FAAST,DMN,AXARY,SEMRE,ZAXOX,CRATT,COSES,MOLLY,WIKKR,WATEX,EWM,SFL,DILLI,CAVRN,FEVOM,INK,YOGSU,MAF,BYPAS,TAYOL,HYMAN,SHEPP,TQA,MEDLY,SITNA,GEENI,CADES,ZOSKU,SICUM,JEN,CELTC,ACUFF,CQY,SWANI,SNOWE,CAPTI,OTTIF,GODHO,GGG,TUYPO,GIDER,BEKEN,LUCEN,EMG,JENNA,WETER,YAKUC,MLU,GALIO,HEGOG,AVONS,GLH,BARGE,DEYEV,AKAYI,CRINK,ZETUR,VOSFY,HLI,JKS,VALER,ROGOE,TEACH,SPARE,OSAYI,BWG";

const loadFaaWaypoints = (): Dict<string, Waypoint> =>
  faaWaypointsSrc.split(";").fold(dict<string, Waypoint>(), (d, rec) => {
    const parts = rec.split(",");
    const name = parts.at(0);
    const lat = parseNum(parts.at(1));
    const lon = parseNum(parts.at(2));
    return d.set(name, { name: name, lat: lat, lon: lon });
  });

const loadFaaAirways = (): Dict<string, List<string>> =>
  faaAirwaysSrc.split(";").fold(dict<string, List<string>>(), (d, rec) => {
    const parts = rec.split(":");
    return d.set(parts.at(0), parts.at(1).split(","));
  });

type UserWpSpec = { readonly name: string; readonly lat: string; readonly lon: string };

const userWpSpecs: List<UserWpSpec> = list(
  { name: "Oilcamp", lat: "36.68471", lon: "-120.50277" },
  { name: "I5.Westshields", lat: "36.77774", lon: "-120.72426" },
  { name: "I5.165", lat: "36.93022", lon: "-120.84068" },
  { name: "I5.VOLTA", lat: "37.01419", lon: "-120.92878" },
  { name: "PT.ALPHA", lat: "37.05665", lon: "-120.96990" },
  { name: "Jellysferry", lat: "N40 19.037", lon: "W122 11.359" },
  { name: "Howie", lat: "N40 21.893", lon: "W122 13.042" },
  { name: "Hale", lat: "N39 33.621", lon: "W119 14.438" },
  { name: "Winnie", lat: "N40 50.499", lon: "W114 12.595" },
  { name: "WindRiver", lat: "N42 43.733", lon: "W108 38.800" },
  { name: "Buff", lat: "N43 59.455", lon: "W103 16.171" },
  { name: "Omega", lat: "N44 53.388", lon: "W95 38.935" },
  { name: "Paul", lat: "N43 22.027", lon: "W89 37.111" },
  { name: "MicrowaveSt", lat: "N40 24.89", lon: "W117 12.37" },
  { name: "RanchTower", lat: "N41 6.16", lon: "W115 5.43" },
  { name: "FremontIsland", lat: "N41 10.49", lon: "W112 20.64" },
  { name: "Tremonton", lat: "N41 42.86", lon: "W112 11.05" },
  { name: "Farson", lat: "N42 6.40", lon: "W109 26.95" },
  { name: "Midwest", lat: "N43 24.49", lon: "W109 16.68" },
  { name: "Bill", lat: "N43 13.96", lon: "W105 15.60" },
  { name: "MMNHS", lat: "N43 52.67", lon: "W101 57.65" },
  { name: "Towers", lat: "N43 34.25", lon: "W92 25.64" },
  { name: "IsletonBridge", lat: "N38 10.32", lon: "W121 35.62" },
  { name: "Mystery15", lat: "N38 46.22", lon: "W122 34.25" },
  { name: "Paskenta", lat: "N39 53.13", lon: "W122 32.36" },
  { name: "Bonanza", lat: "N42 12.15", lon: "W121 24.53" },
  { name: "Silverlake", lat: "N43 07.41", lon: "W121 03.74" },
  { name: "Millican", lat: "N43 52.75", lon: "W120 55.13" },
  { name: "Goering", lat: "N44 05.751", lon: "W120 56.834" },
  { name: "Constantia2", lat: "N39 56.068", lon: "W120 0.831" },
  { name: "Hallelujah2", lat: "N39 46.509", lon: "W120 2.336" },
  { name: "Thunderhill", lat: "N39 32.36", lon: "W122 19.83" },
  { name: "CascadeHighway", lat: "N40 46.63", lon: "W122 19.12" },
  { name: "Eagleville", lat: "N41 18.73", lon: "W120 3.00" },
  { name: "DuckLakePass", lat: "N41 3.00", lon: "W120 3.00" },
);

const setupUserWaypoints = (): Dict<string, Waypoint> =>
  userWpSpecs.fold(dict<string, Waypoint>(), (d, spec) =>
    d.set(spec.name.toUpperCase(), {
      name: spec.name,
      lat: decimalLatitude(spec.lat),
      lon: decimalLongitude(spec.lon),
    }),
  );

type PlanSpec = {
  readonly name: string;
  readonly route: string;
  readonly expectedRoute: string;
  readonly expectedTotal: string;
  readonly expectedGate: string;
};

const planSpecs: List<PlanSpec> = list(
  { name: "Rally Practice 1", route: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 CA67 0CN1 28CA 126kts I5.165 PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", expectedRoute: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 CA67 0CN1 28CA 126kts I5.165 PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", expectedTotal: "52:05", expectedGate: "44:35" },
  { name: "Rally Practice 2", route: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 ECA 343@4 5CL3 67CA 314@12 126kts I5.165 126kts PT.ALPHA|Timing  126kts KLSN Pattern|0:45 Taxi|2:00", expectedRoute: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 ECA 343@4 5CL3 67CA 314@12 126kts I5.165 126kts PT.ALPHA|Timing 126kts KLSN Pattern|0:45 Taxi|2:00", expectedTotal: "1:03:44", expectedGate: "56:14" },
  { name: "Rally Practice 3", route: "KTCY|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|3500|5:00 O27 67CA OILCAMP I5.WESTSHIELDS I5.165 I5.VOLTA PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", expectedRoute: "KTCY|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|3500|5:00 O27 67CA Oilcamp I5.Westshields I5.165 I5.VOLTA PT.ALPHA|Timing KLSN Pattern|0:45 Taxi|2:00", expectedTotal: "1:06:20", expectedGate: "58:50" },
  { name: "Rally Practice 4", route: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 62@3 9CL0 342@9 CL84 28CA 315@10 126kts I5.165 126kts PT.ALPHA|Timing  126kts KLSN Pattern|0:45 Taxi|2:00", expectedRoute: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|5:00 62@3 9CL0 342@9 CL84 28CA 315@10 126kts I5.165 126kts PT.ALPHA|Timing 126kts KLSN Pattern|0:45 Taxi|2:00", expectedTotal: "54:32", expectedGate: "47:02" },
  { name: "Rally Practice 5", route: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|7:00 O27 9CL0 CL01 I5.165 PT.ALPHA KLSN Pattern|0:45 Taxi|2:00", expectedRoute: "C83|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|7:00 O27 9CL0 CL01 I5.165 PT.ALPHA KLSN Pattern|0:45 Taxi|2:00", expectedTotal: "1:01:43", expectedGate: "54:13" },
  { name: "2014 HWD Rally Leg 1", route: "KHWD|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|4:35 VPDUB Climb|8500|6:25 2CL9 Left|+1 09CL Left|+1 O02 Left|+1 77NV Left 126kts HALE|Timing KSPZ Pattern|0:45 Taxi|2:00", expectedRoute: "KHWD|Start Taxi|6:00 Runup|0:30 Taxi|1:00 Takeoff Climb|5500|4:35 VPDUB Climb|8500|6:25 2CL9 Left|+1 09CL Left|+1 O02 Left|+1 77NV Left 126kts HALE|Timing KSPZ Pattern|0:45 Taxi|2:00", expectedTotal: "1:52:28", expectedGate: "1:44:58" },
  { name: "2014 HWD Rally Leg 2", route: "KSPZ|Start Taxi|4:00 Runup|0:30 Taxi|1:00 Takeoff Climb|7500|9:00 NV30 Left MicrowaveSt Left DOBYS Left RanchTower Left 126kts Winnie|Timing KENV Pattern|0:45 Taxi|2:00", expectedRoute: "KSPZ|Start Taxi|4:00 Runup|0:30 Taxi|1:00 Takeoff Climb|7500|9:00 NV30 Left MicrowaveSt Left DOBYS Left RanchTower Left 126kts WINNIE|Timing KENV Pattern|0:45 Taxi|2:00", expectedTotal: "2:03:43", expectedGate: "1:58:13" },
  { name: "San Jose to San Diego", route: "KSJC LICKE SNS V25 REDIN KMYF", expectedRoute: "KSJC LICKE SNS CASRA HAGRO WIGGL LUCAB PRB KIKII POZOE WYNNR RZS ZIQOR DEANO VTU EXERT MERMA LAX HERMO WILMA FERMY ALBAS MINOE PACIF REDIN KMYF", expectedTotal: "2:40:16", expectedGate: "" },
  { name: "San Diego to San Jose", route: "KMYF JOPDO CARIF V23 LAX V299 VTU V25 PRB SARDO RANCK V485 LICKE KSJC", expectedRoute: "KMYF JOPDO CARIF HURSI OCN KELPS DANAH KRAUZ BALBO MIDDS SLI POPPR HERMO LAX SADDE VTU DEANO ZIQOR RZS WYNNR POZOE KIKII PRB SARDO RANCK PANOS ULENY HENCE GILRO LICKE KSJC", expectedTotal: "2:38:48", expectedGate: "" },
  { name: "San Jose to Renton", route: "KSJC SUNOL RBL V23 SEA KRNT", expectedRoute: "KSJC SUNOL RBL BEIRA TAYTO SHATA FOLDS FJS ZUNAS LEANN TALEM LIPWO OED UZEHE BROKN MOURN CURTI SAGIN EUG ALFOR SHEDD MAGOT TURNO EMADE GNNET RAWER CANBY OSWEG BTG ROARK COUGA MALAY ONALS MCKEN SEA KRNT", expectedTotal: "4:23:52", expectedGate: "" },
  { name: "Renton to Willows", route: "KRNT SEA V495 BTG V23 RBL KWLW", expectedRoute: "KRNT SEA CIDUG ALDER TOUTL OKARE BTG OSWEG CANBY RAWER GNNET EMADE TURNO MAGOT SHEDD ALFOR EUG SAGIN CURTI MOURN BROKN UZEHE OED LIPWO TALEM LEANN ZUNAS FJS FOLDS SHATA TAYTO BEIRA RBL KWLW", expectedTotal: "3:27:06", expectedGate: "" },
  { name: "SJC to SEA #1", route: "ksjc sunol 135kts 300@12 rdd 0kts pdx ksea", expectedRoute: "KSJC SUNOL 300@12 135kts RDD PDX KSEA", expectedTotal: "4:33:24", expectedGate: "" },
  { name: "SJC to SEA #2", route: "KSJC SJC V334 SAC V23 BTG V495 SEA KSEA", expectedRoute: "KSJC SJC SUNOL ALTAM OAKEY VISTO SAC CAPTO EYPOF GRIME YUBBA GRIDD TALUM JINGO GONGS RBL BEIRA TAYTO SHATA FOLDS FJS ZUNAS LEANN TALEM LIPWO OED UZEHE BROKN MOURN CURTI SAGIN EUG ALFOR SHEDD MAGOT TURNO EMADE GNNET RAWER CANBY OSWEG BTG OKARE TOUTL ALDER CIDUG SEA KSEA", expectedTotal: "4:23:27", expectedGate: "" },
  { name: "Roseburg to San Jose", route: "KRBG RBG KOLER V495 FJS V23 RBL SUNOL KSJC", expectedRoute: "KRBG RBG KOLER MERLI PAPLE BAYTS FJS FOLDS SHATA TAYTO BEIRA RBL SUNOL KSJC", expectedTotal: "2:33:19", expectedGate: "" },
  { name: "Stockton to Hawthorne 1", route: "KSCK MOD V113 PXN V107 AVE V137 GMN V23 LAX KHHR", expectedRoute: "KSCK MOD PATYY PXN CITIE AVE TAFTO GMN CASTA TWINE CHATY LAX KHHR", expectedTotal: "2:02:15", expectedGate: "" },
  { name: "Stockton to Hawthorne 2", route: "ksck patyy v113 rom v485  exert v25 lax khhr", expectedRoute: "KSCK PATYY ROM EXERT LAX KHHR", expectedTotal: "2:05:38", expectedGate: "" },
  { name: "Austin Exec to Beaumont 1", route: "KEDC HOOKK V306 TNV V574 IAH V222 SHINA KBPT", expectedRoute: "KEDC HOOKK ILEXY JAYJO BLUBL COUTH TNV IAH COSBI TRIOS BDDRO FALSE SHINA KBPT", expectedTotal: "1:20:01", expectedGate: "" },
  { name: "Savannah to Daytona Beach", route: "KSAV KELER V437 COKES KDAB", expectedRoute: "KSAV KELER CATHY STARY HOTAR SUBER JETSO COBOK COKES KDAB", expectedTotal: "1:14:55", expectedGate: "" },
  { name: "Roswell, NM to Longview, TX", route: "KROW Climb|9500|6:00 070@14 HOB V68 PIZON 050@16 V16 ABI V62 JEN V94 OTTIF KGGG", expectedRoute: "KROW Climb|9500|6:00 70@14 HOB ZUSDA GECKE ANEEL PIZON 50@16 ABI FLECK GEENI CADES ZOSKU SICUM JEN CELTC ACUFF CQY SWANI SNOWE CAPTI OTTIF KGGG", expectedTotal: "3:58:24", expectedGate: "" },
  { name: "Bakersfield to Santa Rosa 7", route: "KBFL EHF V23 LIN CCR CROIT SGD KSTS", expectedRoute: "KBFL EHF DELNO PONDD PIXEY LATON FRAME CZQ OXVEV BEREN LAPOW UYOKA EBTUW TURLO NEBBY AWALI HONEZ WRAPS LIN CCR CROIT SGD KSTS", expectedTotal: "1:59:11", expectedGate: "" },
  { name: "Great Falls to Boeing King Field 1", route: "KGTF GTF V120 MLP V2 GEG V120 NORMY KBFI", expectedRoute: "KGTF GTF SHIMY CHARL HANIM EDOBE MLP HILIE HIPRR ROPES GEG EPAFY OWOSE WIPES EPH OZALI EAT CASHS CUNUR WINIM FITGA NORMY KBFI", expectedTotal: "3:08:44", expectedGate: "" },
);

type PlanOut = {
  readonly legs: Int;
  readonly totalSec: Int;
  readonly gateSec: Int;
  readonly totalDist: number;
  readonly passed: Int;
};

const executePlan = (
  userWps: Dict<string, Waypoint>,
  faaWps: Dict<string, Waypoint>,
  airways: Dict<string, List<string>>,
  spec: PlanSpec,
): PlanOut => {
  const toks = splitNonEmptySpaces(spec.route);
  const parsed = parseRouteLoop(userWps, faaWps, airways, toks, 0, "", {
    legs: list<Leg>(),
    defaultWindDir: 0,
    defaultWindSpeed: 0,
    tasOverride: 0,
    startLoc: none<GeoLocation>(),
  });
  const initLegs = parsed.legs.map(initLeg);
  const haveStart = initLegs.any((l) => l.startFlightTiming);
  const haveStop = initLegs.any((l) => l.stopFlightTiming);
  const withStart = !haveStart && initLegs.len() > 0 ? initLegs.set(0, setStartFlag(initLegs.at(0))) : initLegs;
  const withStop =
    !haveStop && withStart.len() > 0
      ? withStart.set(withStart.len() - 1, setStopFlag(withStart.at(withStart.len() - 1)))
      : withStart;
  const fwd = updateForwardLoop(withStop, 0);
  const bwd = updateBackwardLoop(fwd, fwd.len() - 1);
  const totalSec = bwd.len() > 0 ? bwd.at(0).estTimeRemaining : 0;
  const gateSec = bwd.fold(0, (g, l) => (l.startFlightTiming ? l.estTimeRemaining : g));
  const totalDist = bwd.len() > 0 ? bwd.at(0).distanceRemaining : 0.0;
  const resolved = formatRouteLoop(bwd, 0, 0, 0, "");
  const routeOk = resolved === spec.expectedRoute;
  const totalOk = formatTime(totalSec) === spec.expectedTotal;
  const gateOk = spec.expectedGate === "" || formatTime(gateSec) === spec.expectedGate;
  return {
    legs: bwd.len(),
    totalSec: totalSec,
    gateSec: gateSec,
    totalDist: totalDist,
    passed: routeOk && totalOk && gateOk ? 1 : 0,
  };
};

type BenchAcc = {
  readonly passed: Int;
  readonly totalLegs: Int;
  readonly totalSec: Int;
  readonly totalDist: number;
};

const runPlansLoop = (
  userWps: Dict<string, Waypoint>,
  faaWps: Dict<string, Waypoint>,
  airways: Dict<string, List<string>>,
  i: Int,
  acc: BenchAcc,
): BenchAcc => {
  const out =
    i < planSpecs.len()
      ? executePlan(userWps, faaWps, airways, planSpecs.at(i))
      : { legs: 0, totalSec: 0, gateSec: 0, totalDist: 0.0, passed: 0 };
  return i >= planSpecs.len()
    ? acc
    : runPlansLoop(userWps, faaWps, airways, i + 1, {
        passed: acc.passed + out.passed,
        totalLegs: acc.totalLegs + out.legs,
        totalSec: acc.totalSec + out.totalSec,
        totalDist: acc.totalDist + out.totalDist,
      });
};

const runIterations = (
  faaWps: Dict<string, Waypoint>,
  airways: Dict<string, List<string>>,
  iter: Int,
  limit: Int,
  acc: BenchAcc,
): BenchAcc => {
  const userWps = iter < limit ? setupUserWaypoints() : dict<string, Waypoint>();
  return iter >= limit
    ? acc
    : runIterations(faaWps, airways, iter + 1, limit, runPlansLoop(userWps, faaWps, airways, 0, acc));
};

const run = (): string => {
  const faaWps = loadFaaWaypoints();
  const airways = loadFaaAirways();
  const res = runIterations(faaWps, airways, 0, 90, { passed: 0, totalLegs: 0, totalSec: 0, totalDist: 0.0 });
  return `${res.passed.show()} ${res.totalLegs.show()} ${res.totalSec.show()} ${res.totalDist.toFixed(2)}`;
};

export const main: Main = run();
