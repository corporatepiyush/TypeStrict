const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;const seen=new Set();let seed=47,out=[];
for(let i=0;i<200000;i++){seed=next(seed);seen.add(pick(seed,60000)+pick(next(seed),3)*100000);seed=next(seed);if(i%50000===49999)out.push(`${seen.size}:true`);}console.log(out.join(" "));
