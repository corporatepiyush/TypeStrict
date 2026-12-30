-- Control: each handle used once, in linear positions. Must compile and run.
data S = Opened | Closed

data File : S -> Type where
  MkFile : File s

openF : (1 _ : ((1 _ : File Opened) -> r)) -> r
openF k = k MkFile

close : (1 _ : File Opened) -> File Closed
close MkFile = MkFile

dispose : (1 _ : File Closed) -> String
dispose MkFile = "closed"

readF : (1 _ : File Opened) -> String
readF MkFile = "data"

data Both : Type where
  MkBoth : (1 _ : String) -> (1 _ : String) -> Both

show' : Both -> String
show' (MkBoth a b) = a ++ " " ++ b

main : IO ()
main = putStrLn (show' (MkBoth (openF (\h => dispose (close h))) (openF (\h => readF h))))
