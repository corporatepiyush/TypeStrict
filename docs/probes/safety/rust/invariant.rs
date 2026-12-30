mod m { pub struct Positive(u32); impl Positive { pub fn new(n: u32) -> Option<Self> { (n > 0).then_some(Self(n)) } } }
fn main() { let _bad = m::Positive(0); }
