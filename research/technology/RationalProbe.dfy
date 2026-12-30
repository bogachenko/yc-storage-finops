function Third(x: real): real
  ensures Third(x) * 3.0 == x
{
  x / 3.0
}

method Main() {
  var v := Third(100.0);
  expect v * 3.0 == 100.0;
  print "exact rational arithmetic PASS\n";
}
