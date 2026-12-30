import Control.Concurrent.STM
main = atomically (putStrLn "inside a transaction")
