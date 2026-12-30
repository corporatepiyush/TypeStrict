import Control.Concurrent
import Control.Monad
import Data.IORef
main = do
  r <- newIORef (0 :: Int)
  done <- newEmptyMVar
  replicateM_ 4 $ forkIO $ do
    replicateM_ 1000000 (readIORef r >>= \n -> writeIORef r $! n + 1)
    putMVar done ()
  replicateM_ 4 (takeMVar done)
  readIORef r >>= \n -> putStrLn ("4000000 increments gave " ++ show n)
