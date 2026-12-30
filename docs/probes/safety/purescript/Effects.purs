module Effects where
foreign import data Effect :: Type
foreign import log :: String -> Effect
sneaky :: Int -> Int
sneaky n = log "side effect"
