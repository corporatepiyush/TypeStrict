const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),mix=(h,v)=>(h*131+v)%1000000007;
let seed=12,top=[];for(let i=0;i<2000000;i++){seed=next(seed);const x=Math.floor(seed/8)%1000000007;if(top.length<100){top.push(x);top.sort((a,b)=>a-b);}else if(top[0]<x){let lo=0,hi=100;while(lo<hi){const m=(lo+hi)>>1;top[m]<x?lo=m+1:hi=m;}top.splice(lo,0,x);top.shift();}}
console.log(`${top.length} ${top[0]} ${top.reduce(mix,0)}`);
