external lies : int -> string = "%identity"
let () = ignore (lies 1); print_endline "a false foreign type was accepted"
