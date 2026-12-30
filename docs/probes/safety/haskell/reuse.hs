{-# LANGUAGE DataKinds, KindSignatures #-}
import Data.IORef
data S = Opened | Closed
newtype File (s :: S) = File (IORef Bool)
open = File <$> newIORef True :: IO (File 'Opened)
close :: File 'Opened -> IO (File 'Closed)
close (File r) = writeIORef r False >> pure (File r)
readF :: File 'Opened -> IO String
readF (File r) = (\ok -> if ok then "data" else "READ AFTER CLOSE") <$> readIORef r
main = do
  h <- open
  _ <- close h
  readF h >>= putStrLn
