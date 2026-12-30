twice :: Int -> Int
twice n = putStrLn "side effect" `seq` n * 2
sneaky :: Int -> Int
sneaky n = do
  putStrLn "side effect"
  pure n
main = pure ()
