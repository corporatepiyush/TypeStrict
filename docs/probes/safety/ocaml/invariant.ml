module Percent : sig
  type t = private int
  val make : int -> t option
end = struct
  type t = int
  let make n = if n >= 0 && n <= 100 then Some n else None
end
let bad : Percent.t = 150
