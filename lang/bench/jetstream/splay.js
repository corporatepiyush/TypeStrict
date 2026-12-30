const node=(key,left,right)=>({key,left,right});
function split(t,p){if(!t)return[null,null];if(t.key<=p){const r=t.right;if(!r)return[t,null];if(r.key<=p){const[a,b]=split(r.right,p);return[node(r.key,node(t.key,t.left,r.left),a),b];}const[a,b]=split(r.left,p);return[node(t.key,t.left,a),node(r.key,b,r.right)];}
const l=t.left;if(!l)return[null,t];if(l.key<=p){const[a,b]=split(l.right,p);return[node(l.key,l.left,a),node(t.key,b,t.right)];}const[a,b]=split(l.left,p);return[a,node(l.key,b,node(t.key,l.right,t.right))];}
const insert=(t,k)=>{const[a,b]=split(t,k);return node(k,a,b);};
const without=t=>!t?null:!t.right?t.left:node(t.key,t.left,without(t.right));
const largest=(t,o)=>{while(t){o=t.key;t=t.right;}return o;};
const join=(a,b)=>!a?b:node(largest(a,0),without(a),b);
const remove=(t,k)=>{const[a,b]=split(t,k);if(!a)return b;return largest(a,-1)===k?join(without(a),b):join(a,b);};
const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n);
let t=null,s=42;for(let i=0;i<8000;i++){s=next(s);t=insert(t,s%1000003);}
for(let i=0;i<200000;i++){const big=largest(t,0);s=next(s);t=remove(insert(t,s%1000003),big);}
const sum=t=>!t?0:sum(t.left)+t.key+sum(t.right);console.log(String(sum(t)));
