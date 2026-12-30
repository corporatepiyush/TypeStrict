const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
function expr(seed,d){const a=next(seed),w=Math.floor(a/256)%5;if(d>=6||w===0)return[String(pick(a,997)),a];if(w===1){const[t,s]=expr(a,d+1);return[`-(${t})`,s];}
const[l,s1]=expr(a,d+1),[r,s2]=expr(s1,d+1),op=w===2?'+':w===3?'-':'*';return[w===4?`${l}${op}${r}`:`(${l}${op}${r})`,s2];}
const value=t=>{let i=0;const code=()=>t[i];function atom(){if(t[i]==='('){i++;const v=sum();i++;return v;}if(t[i]==='-'){i++;return -atom();}let v=0n;while(t[i]>='0'&&t[i]<='9')v=v*10n+BigInt(t[i++]);return v;}
function product(){let v=atom();while(t[i]==='*'){i++;v=(v*atom())%1000003n;}return v;}function sum(){let v=product();while(t[i]==='+'||t[i]==='-'){const op=t[i++];const r=product();v=(op==='+'?v+r:v-r)%1000003n;}return v;}return Number(sum());};
let seed=17,h=0;for(let i=0;i<=5000;i++){const[t,s]=expr(seed,0);const v=value(t);if(i<5000)h=mix(mix(mix(h,v+1000003),v+1000003),1);seed=s;}console.log(String(h));
