save : IO (Either String ())
save = pure (Left "disk full")
main : IO ()
main = do
  _ <- save
  putStrLn "carried on silently"
