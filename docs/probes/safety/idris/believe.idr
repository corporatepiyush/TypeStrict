lie : Int -> String
lie = believe_me
main : IO ()
main = do let s = lie 1
          putStrLn "a false type was accepted"
