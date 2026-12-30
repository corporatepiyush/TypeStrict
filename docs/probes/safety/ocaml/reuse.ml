(* Typed state alone does not stop the OLD handle being used after close. *)
module File : sig
  type opened
  type closed
  type 's t
  val openf : string -> opened t
  val read : opened t -> string
  val close : opened t -> closed t
end = struct
  type opened
  type closed
  type 's t = bool ref
  let openf _ = ref true
  let read h = if !h then "data" else "READ AFTER CLOSE"
  let close h = h := false; h
end
let () =
  let h = File.openf "a" in
  let _ = File.close h in
  print_endline (File.read h)
