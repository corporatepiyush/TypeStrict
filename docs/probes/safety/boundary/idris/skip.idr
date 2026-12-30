-- Building the value without running the check must not compile.
import Data.Nat
import Data.String

record Port where
  constructor MkPort
  value : Nat
  0 nonZero : IsSucc value

unchecked : Nat -> Port
unchecked n = MkPort n ItIsSucc

main : IO ()
main = pure ()
