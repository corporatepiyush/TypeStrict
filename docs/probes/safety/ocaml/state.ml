(* A handle's state is part of its type: reading a closed one does not compile. *)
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
  type 's t = string
  let openf p = p
  let read h = h
  let close h = h
end
let h = File.openf "a"
let c = File.close h
let _ = File.read c
