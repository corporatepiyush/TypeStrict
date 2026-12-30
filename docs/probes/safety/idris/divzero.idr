import System
main : IO ()
main = do a <- getArgs
          let n : Int = cast (length a)
          printLn (100 `div` (n - 1))
