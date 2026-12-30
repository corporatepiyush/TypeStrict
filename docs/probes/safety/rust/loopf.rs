#![allow(unconditional_recursion, dead_code)]
fn spin(n: u32) -> u32 { if n == u32::MAX { 0 } else { spin(n) } }
fn main() { println!("type-checked"); }
