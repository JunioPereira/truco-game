// Static Web Apps hosts the UI separately. Local and Go-hosted builds use /ws.
export const apiHost = location.hostname.endsWith('.azurestaticapps.net')
  ? 'jcp-truco-online-api-avbuddd0cdayb2ba.westus2-01.azurewebsites.net'
  : ''
