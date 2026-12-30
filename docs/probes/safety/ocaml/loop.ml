(* accepted by the type checker; never returns, so it is only type-checked *)
let rec spin (n : int) : int = spin n
let () = print_endline "type-checked"
