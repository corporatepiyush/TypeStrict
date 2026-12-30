import System
main : IO ()
main = do a <- getArgs
          let n : Int = cast (length a)
          printLn (9223372036854775807 + n)
