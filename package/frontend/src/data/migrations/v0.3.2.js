// v0.3.2 lets a rotation hold joint strikes (星结合击, `{action: 'jointStrike'}`), offered
// once the dummy's toughness is down to its last 27.5%, and gives each kibo a potential
// (潜能, `kibo.potential`), present only while a dimension is set below SSS. A team saved
// before has neither: its rotation and kibo load as they are, every kibo at SSS. The version
// keeps older builds from dropping either unnoticed.
export function migrate({ team, sequence }) {
  return { team, sequence };
}
