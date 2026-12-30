let count = ref 0
let work () = for _ = 1 to 1_000_000 do incr count done
let () =
  let d = Domain.spawn work in
  work (); Domain.join d;
  Printf.printf "2000000 increments gave %d\n" !count
