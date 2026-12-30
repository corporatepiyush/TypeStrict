const mix=(h,v)=>(h*131+v)%1000000007;let xs=[];for(let n=20000;n>0;n--)xs.push((n*7919)%10007);let h=0;const total=xs.length;
for(let k=0;k<=300;k++){const cut=(k*131)%5000;const m=xs.slice(cut).concat(xs.slice(0,cut));const e=m.filter(x=>x%2===0).map(x=>x+k);const s=m.slice(0,500).sort((a,b)=>a-b);const f=s.find(x=>k<x);h=mix(mix(mix(h,e.reduce((t,x)=>t+x,0)),f===undefined?-1:f),m[cut]);if(k<300)xs=m;}
console.log(`${total} ${h}`);
