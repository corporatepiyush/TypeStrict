// Deriving Default next to a validated constructor reopens the hole.
mod m {
    #[derive(Default)]
    pub struct Positive(u32);
    impl Positive { pub fn get(&self) -> u32 { self.0 } }
}
fn main() { println!("positive = {}", m::Positive::default().get()); }
