import System
total
share : Int -> Int -> Int
share a b = a `div` b
main : IO ()
main = do a <- getArgs
          let n : Int = cast (length a)
          printLn (share 100 (n - 1))
