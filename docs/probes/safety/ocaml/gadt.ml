type _ expr =
  | Int : int -> int expr
  | Eq : int expr * int expr -> bool expr
let rec eval : type a. a expr -> a = function
  | Int n -> n
  | Eq (a, b) -> eval a = eval b
let () = Printf.printf "%b\n" (eval (Eq (Int 1, Int 1)))
