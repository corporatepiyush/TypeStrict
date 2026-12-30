sneaky : Int -> Int
sneaky n = do putStrLn "side effect"
              n
main : IO ()
main = pure ()
