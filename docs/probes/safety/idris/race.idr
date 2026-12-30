import Data.IORef
import System.Concurrency
bump : IORef Int -> Nat -> IO ()
bump r Z = pure ()
bump r (S k) = do modifyIORef r (+ 1)
                  bump r k
main : IO ()
main = do r <- newIORef 0
          a <- fork (bump r 1000000)
          b <- fork (bump r 1000000)
          threadWait a
          threadWait b
          n <- readIORef r
          putStrLn ("2000000 increments gave " ++ show n)
