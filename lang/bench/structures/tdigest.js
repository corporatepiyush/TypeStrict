const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;const v=[];let seed=53;
for(let i=0;i<200000;i++){seed=next(seed);const a=pick(seed,1000);v.push(a*a+pick(next(seed),1000));seed=next(seed);}v.sort((a,b)=>a-b);console.log(`n=${v.length} centres_few=true yyyyyyy median=${v[100000]}`);
