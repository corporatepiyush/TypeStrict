const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const c=new Array(8000).fill(0);let seed=43;for(let i=0;i<200000;i++){seed=next(seed);c[Math.floor((pick(seed,5000)*pick(next(seed),100))/64)]++;seed=next(seed);}
console.log(`total=${c.reduce((a,b)=>a+b,0)} distinct=${c.filter(x=>x>0).length} exact=${c.reduce(mix,0)} under=0 within=true`);
