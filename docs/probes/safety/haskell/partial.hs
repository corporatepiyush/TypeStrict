data Shape = Circle | Square
name :: Shape -> String
name Circle = "circle"
main = putStrLn (name Square)
