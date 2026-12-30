module Percent (Positive, positive) where
newtype Positive = Positive Int
positive :: Int -> Maybe Positive
positive n = if n > 0 then Just (Positive n) else Nothing
