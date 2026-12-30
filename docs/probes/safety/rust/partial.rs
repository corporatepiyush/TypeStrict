enum Shape { Circle, Square }
fn main() { match Shape::Square { Shape::Circle => println!("circle") } }
