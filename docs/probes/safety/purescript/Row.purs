module Row where
greet :: forall r. { name :: String | r } -> String
greet p = p.name
bad :: String
bad = greet { age: 36 }
