import Data.Nat
record Positive where
  constructor MkPositive
  value : Nat
  0 ok : IsSucc value
bad : Positive
bad = MkPositive 0 ItIsSucc
main : IO ()
main = pure ()
