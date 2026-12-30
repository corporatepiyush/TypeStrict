// Mathematics on `number`, which is an IEEE double.
interface Number {
  sqrt(): number; abs(): number; floor(): number; ceil(): number; round(): number; trunc(): number; sin(): number; cos(): number; tan(): number; asin(): number; acos(): number; atan(): number; exp(): number; log(): number;
  pow(exponent: number): number;
  atan2(x: number): number; // the receiver is y
  min(other: number): number;
  max(other: number): number;
  toInt(): Option<Int>; // the whole part; none for NaN and what no Int holds
  toFixed(digits: Int): string;
}
