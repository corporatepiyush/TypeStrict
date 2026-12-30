// C's abs takes and returns int; this declaration is false.
unsafe extern "C" { safe fn abs(x: f64) -> f64; }
fn main() { println!("{}", abs(-5.0)); println!("a false foreign type was accepted"); }
