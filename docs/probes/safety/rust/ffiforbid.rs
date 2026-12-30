#![forbid(unsafe_code)]
unsafe extern "C" { safe fn abs(x: f64) -> f64; }
fn main() { println!("{}", abs(-5.0)); }
