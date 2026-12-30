fn save() -> Result<(), String> { Err("disk full".into()) }
fn main() { save(); let _ = save(); println!("carried on"); }
