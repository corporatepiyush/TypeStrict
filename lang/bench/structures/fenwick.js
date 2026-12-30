const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
// sums by blocks of 317, the naive way to check the tree
const B=317,v=new Array(100001).fill(0),bl=new Array(400).fill(0);const pre=i=>{let t=0,k=0;for(;(k+1)*B<=i+1;k++)t+=bl[k];for(let j=k*B;j<=i;j++)t+=v[j];return t;};
let seed=37,seen=0;for(let i=0;i<400000;i++){const a=next(seed),b=next(a),at=pick(a,100000)+1,to=pick(b,100000)+1;if(Math.floor(a/8)%2===0){const d=pick(b,1000);v[at]+=d;bl[Math.floor(at/B)]+=d;}else seen=mix(seen,pre(Math.max(at,to))-pre(Math.min(at,to)));seed=b;}
console.log(`${pre(100000)} ${seen}`);
