{-# LANGUAGE GADTs #-}
data Expr a where
  Lit :: Int -> Expr Int
  Eq  :: Expr Int -> Expr Int -> Expr Bool
bad = Eq (Lit 1) (Eq (Lit 1) (Lit 1))
main = pure ()
