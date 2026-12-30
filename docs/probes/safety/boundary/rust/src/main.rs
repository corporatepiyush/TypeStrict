// Parse, don't validate: a Port can only exist if it is in range.
use serde::Deserialize;

#[derive(Deserialize, Debug)]
#[serde(try_from = "i64")]
struct Port(u16);

impl TryFrom<i64> for Port {
    type Error = String;
    fn try_from(n: i64) -> Result<Self, String> {
        u16::try_from(n).ok().filter(|p| *p > 0).map(Port).ok_or(format!("bad port {n}"))
    }
}

#[derive(Deserialize, Debug)]
#[allow(dead_code)]
#[serde(deny_unknown_fields)]
struct Config {
    host: String,
    port: Port,
}

// default: derive and nothing else.
#[derive(Deserialize, Debug)]
#[allow(dead_code)]
struct Plain {
    host: String,
    port: u16,
    note: Option<String>,
}

fn main() {
    let cases = [
        ("missing field", r#"{"host":"a"}"#),
        ("unknown field", r#"{"host":"a","port":1,"admin":true}"#),
        ("duplicate key", r#"{"host":"a","port":1,"port":2}"#),
        ("wrong case", r#"{"host":"a","PORT":7}"#),
        ("null", r#"{"host":"a","port":null}"#),
        ("breaks invariant", r#"{"host":"a","port":0}"#),
        ("wrong type", r#"{"host":"a","port":"x"}"#),
        ("valid", r#"{"host":"a","port":8080}"#),
    ];
    for (name, doc) in cases {
        match serde_json::from_str::<Plain>(doc) {
            Ok(p) => println!("{name}: default accepted port={}", p.port),
            Err(_) => println!("{name}: default rejected"),
        }
        match serde_json::from_str::<Config>(doc) {
            Ok(c) => println!("{name}: accepted {c:?}"),
            Err(_) => println!("{name}: rejected"),
        }
    }
}
