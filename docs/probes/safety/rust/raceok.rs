// Control for race.rs: the same two threads through a mutex. Must compile and run.
fn main() {
    let count = std::sync::Mutex::new(0);
    std::thread::scope(|s| {
        s.spawn(|| *count.lock().unwrap() += 1);
        s.spawn(|| *count.lock().unwrap() += 1);
    });
    println!("{}", count.lock().unwrap());
}
