module Ffi where
foreign import data Effect :: Type
foreign import lie :: Int -> String
foreign import log :: String -> Effect
main :: Effect
main = log (lie 1)
