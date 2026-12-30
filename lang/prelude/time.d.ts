// Time. An Instant is a point; a Duration is a length. Two instants cannot be added, and a
// duration is not a number of anything until it is asked for one.
// Imported by name: `import { ... } from "std/time"`.
declare module "std/time" {
  interface Instant extends Inert {
    plus(length: Duration): Instant;
    minus(length: Duration): Instant;
    since(earlier: Instant): Duration;
    isBefore(other: Instant): boolean;
    equals(other: Instant): boolean;
    epochMillis(): Int;
    iso(): string; // 2026-12-27T13:05:09.25Z: no trailing zeros in the fraction
    at(zone: Zone): DateTime; // what a clock there shows
  }
  interface Duration extends Inert {
    plus(other: Duration): Duration;
    minus(other: Duration): Duration;
    times(count: Int): Duration;
    isLongerThan(other: Duration): boolean;
    millis(): Int;
    seconds(): Int;
    readonly [showableBrand]: true;
    show(): string;
  }
  interface Zone extends Inert { name(): string }
  type Weekday = "monday" | "tuesday" | "wednesday" | "thursday" | "friday" | "saturday" | "sunday";
  // An instant seen in a zone.
  interface DateTime extends Inert {
    year(): Int; month(): Int; day(): Int;
    hour(): Int; minute(): Int; second(): Int;
    weekday(): Weekday;
    date(): CivilDate;
    clock(): string; // 13:05:09
    iso(): string; // with its offset
    offsetMinutes(): Int;
    instant(): Instant;
  }
  // A day of the calendar, with no time and no zone. There is no 30th of February.
  interface CivilDate extends Inert {
    year(): Int; month(): Int; day(): Int;
    weekday(): Weekday;
    plusDays(count: Int): CivilDate;
    plusMonths(count: Int): CivilDate; // the 31st becomes the last day of a shorter month
    daysUntil(later: CivilDate): Int;
    isBefore(other: CivilDate): boolean;
    equals(other: CivilDate): boolean;
    iso(): string; // 2026-12-27
    startIn(zone: Zone): Instant;
  }
  const utc: Zone;
  function zoneNamed(name: string): Option<Zone>; // "Asia/Kolkata"
  function currentTime(): IO<Instant, never, "clock">;
  function instantAt(epochMillis: Int): Instant;
  function parseInstant(text: string): Option<Instant>; // RFC 3339
  function dateOf(year: Int, month: Int, day: Int): Option<CivilDate>;
  function parseDate(text: string): Option<CivilDate>;
  function today(zone: Zone): IO<CivilDate, never, "clock">;
  function millisOf(count: Int): Duration;
  function secondsOf(count: Int): Duration;
  function minutesOf(count: Int): Duration;
  function hoursOf(count: Int): Duration;
}
