module broken {
  var x: int
  action init = x' = "zero"
  action step = x' = x + 1
}
