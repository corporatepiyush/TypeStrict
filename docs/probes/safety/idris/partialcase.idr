data Shape = Circle | Square
name : Shape -> String
name Circle = "circle"
main : IO ()
main = putStrLn (name Square)
