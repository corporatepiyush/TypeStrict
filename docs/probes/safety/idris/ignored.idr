save : IO (Either String ())
save = pure (Left "disk full")
main : IO ()
main = do
  save
  putStrLn "carried on"
