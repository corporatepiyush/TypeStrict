module Reuse where
foreign import data Effect :: Type
data Opened
data Closed
foreign import data File :: Type -> Type
foreign import openF :: (File Opened -> Effect) -> Effect
foreign import close :: (File Closed -> Effect) -> File Opened -> Effect
foreign import readF :: File Opened -> Effect
main :: Effect
main = openF \h -> close (\_ -> readF h) h
