const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const a=new Array(1024).fill(0);let seed=4,w=0,t=0,seen=0;for(let i=0;i<1000000;i++){seed=next(seed);const x=pick(seed,1000),at=w%1024;t+=x-(w>=1024?a[at]:0);a[at]=x;w++;seen=mix(seen,t);}console.log(`${w} ${t} ${seen}`);
