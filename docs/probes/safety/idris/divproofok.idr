-- Control: division that demands an erased proof the divisor is not zero.
import Data.Nat

total
share : (a, b : Nat) -> {auto 0 ok : NonZero b} -> Nat
share a b = divNatNZ a b ok

main : IO ()
main = printLn (share 100 4)
