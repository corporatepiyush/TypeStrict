import System.Environment
main = getArgs >>= \a -> print (1 `div` length a)
