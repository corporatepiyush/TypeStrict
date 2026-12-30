let save () : (unit, string) result = Error "disk full"
let () = let _ = save () in print_endline "carried on silently"
