{-# LANGUAGE LinearTypes, DataKinds, KindSignatures #-}
-- Control: each handle used once. Must compile and run.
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

main = case Both (openF (\h -> dispose (close h))) (openF (\h -> readF h)) of
  Both a b -> putStrLn (a ++ " " ++ b)
