type _ expr = Int : int -> int expr | Eq : int expr * int expr -> bool expr
let bad = Eq (Int 1, Eq (Int 1, Int 1))
