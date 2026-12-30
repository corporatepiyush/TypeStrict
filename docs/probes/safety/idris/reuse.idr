-- Close a handle, then read the old one. Must be rejected for using h twice.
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
main = putStrLn (show' (openF (\h => MkBoth (dispose (close h)) (readF h))))
