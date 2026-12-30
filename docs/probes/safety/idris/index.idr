import Data.Vect
xs : Vect 1 Int
xs = [1]
main : IO ()
main = printLn (index 1 xs)
