module Absent where
data Maybe a = Nothing | Just a
find :: Maybe String
find = Nothing
greeting :: String
greeting = find
