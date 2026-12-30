const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),mix=(h,v)=>(h*131+v)%1000000007;
let f=[],b=[],seed=2,seen=0;const size=()=>f.length+b.length;const rebalance=()=>{if(!f.length&&b.length){const n=Math.ceil(b.length/2);f=b.splice(0,n).reverse();}else if(!b.length&&f.length){const n=Math.ceil(f.length/2);b=f.splice(0,n).reverse();}};
const front=()=>size()===0?-1:(f.length?f[f.length-1]:b[0]);const back=()=>size()===0?-1:(b.length?b[b.length-1]:f[0]);
for(let i=0;i<1000000;i++){seed=next(seed);const w=Math.floor(seed/256)%7;if(w<=1)b.push(i);else if(w<=3)f.push(i);else if(w===4){if(size()){rebalance();b.length?b.pop():f.shift();}}else if(w===5){if(size()){rebalance();f.length?f.pop():b.shift();}}seen=mix(mix(seen,front()),back());}
console.log(`${size()} ${seen}`);
