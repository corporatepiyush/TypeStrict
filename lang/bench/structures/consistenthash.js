const S=1073741824n,mix=(h,v)=>(h*131+v)%1000000007;
const scramble=x=>{const a=BigInt.asIntN(64,BigInt(x)*-7046029254386353131n);return Number((a^(a>>29n))&(S-1n));};
const build=servers=>{const m=new Map();for(const s of servers)for(let i=0;i<160;i++)m.set(scramble(s*1000003+i),s);const k=[...m.keys()].sort((a,b)=>a-b);return{m,k};};
const owner=(r,key)=>{const p=scramble(key+77);let lo=0,hi=r.k.length;while(lo<hi){const x=(lo+hi)>>1;r.k[x]<p?lo=x+1:hi=x;}return r.m.get(lo<r.k.length?r.k[lo]:r.k[0]);};
const ten=build([0,1,2,3,4,5,6,7,8,9]);const nine=build([0,1,2,4,5,6,7,8,9]);const b=[],a=[];for(let k=0;k<100000;k++){b.push(owner(ten,k));a.push(owner(nine,k));}
let moved=0,wrong=0;for(let i=0;i<b.length;i++){if(b[i]!==a[i]){moved++;if(b[i]!==3)wrong++;}}const loads=Array(10).fill(0);for(const o of b)loads[o]++;
console.log(`${ten.k.length} moved=${moved} wrong=${wrong} hash=${b.reduce(mix,0)} least=${5000<Math.min(...loads)}`);
