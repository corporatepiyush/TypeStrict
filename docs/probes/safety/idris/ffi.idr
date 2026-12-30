-- C's abs takes and returns int; this declaration is false.
%foreign "C:abs,libc"
lie : Double -> Double
main : IO ()
main = do printLn (lie (-5.0))
          putStrLn "a false foreign type was accepted"
