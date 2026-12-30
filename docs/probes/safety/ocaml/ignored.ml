let save () : (unit, string) result = Error "disk full"
let () = save (); print_endline "carried on"
