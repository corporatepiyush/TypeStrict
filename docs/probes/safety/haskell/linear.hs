{-# LANGUAGE LinearTypes, DataKinds, KindSignatures #-}
-- Close a handle, then read the old one. Must be rejected.
data S = Opened | Closed
data File (s :: S) = File

openF :: (File 'Opened %1 -> r) %1 -> r
openF k = k File

close :: File 'Opened %1 -> File 'Closed
close File = File

dispose :: File 'Closed %1 -> String
dispose File = "closed"

readF :: File 'Opened %1 -> String
readF File = "data"

data Both = Both String String

main = case openF (\h -> Both (dispose (close h)) (readF h)) of
  Both a b -> putStrLn (a ++ " " ++ b)
