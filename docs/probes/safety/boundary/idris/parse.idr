-- A run-time check produces a compile-time proof; code downstream demands it.
import Data.Nat
import Data.String

record Port where
  constructor MkPort
  value : Nat
  0 nonZero : IsSucc value

parsePort : String -> Maybe Port
parsePort s = case parsePositive {a = Nat} s of
  Nothing => Nothing
  Just n => case isItSucc n of
    Yes prf => Just (MkPort n prf)
    No _ => Nothing

listen : Port -> String
listen p = "listening on " ++ show p.value

report : String -> String
report s = maybe ("rejected " ++ show s) listen (parsePort s)

main : IO ()
main = traverse_ (putStrLn . report) ["8080", "0", "-1", "abc"]
