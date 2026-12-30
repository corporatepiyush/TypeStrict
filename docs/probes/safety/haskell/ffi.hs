{-# LANGUAGE ForeignFunctionInterface #-}
-- C's abs takes and returns int; this declaration is false.
foreign import ccall "stdlib.h abs" lie :: Double -> Double
main = print (lie (-5.0)) >> putStrLn "a false foreign type was accepted"
