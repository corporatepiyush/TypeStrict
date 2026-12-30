// Control for reuse.rs: read first, then close. Must compile and run.
struct File;
impl File { fn close(self) {} fn read(&self) -> &str { "data" } }
fn main() { let h = File; println!("{}", h.read()); h.close(); }
