save :: IO (Either String ())
save = pure (Left "disk full")
main = do
  save
  putStrLn "carried on"
