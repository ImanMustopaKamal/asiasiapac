function factor(n) {
  if (n === 0) {
    return 1
  }
  let result = 1;
  for (let i = 1; i <= n; i++) {
    result = result * i;
  }
  return result;
}

function f(n) {
  const fact = factor(n);
  const deno = Math.pow(2, n);
  return Math.ceil(fact / deno);
}

for (let i = 0; i <= 10; i++) {
  console.log(`f(${i}) = ${f(i)}`);
}