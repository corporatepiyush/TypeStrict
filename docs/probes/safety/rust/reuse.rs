struct File;
impl File { fn close(self) {} fn read(&self) -> &str { "data" } }
fn main() { let h = File; h.close(); println!("{}", h.read()); }
