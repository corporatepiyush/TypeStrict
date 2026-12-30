open Effect
type _ Effect.t += Ask : int Effect.t
let () = print_int (perform Ask)
