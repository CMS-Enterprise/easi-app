const admin = {
  title: 'Additional information',
  description:
    'This request is a part of the system, service, or contract indicated below. Any related requests are displayed because they are linked to the same system.',
  somethingIncorrect: 'See something incorrect?',
  editInformation: 'Edit information',
  component: 'CMS component owner',
  businessOwner: 'Business Owner',
  viewSystem: 'View system profile',
  systemUnavailable: 'System no longer available',
  systemUnavailableDescription:
    'This linked system is no longer available in CEDAR, so EASi cannot display its details.',
  serviceOrContract: 'Service or contract names',
  contractNumber: 'Contract number',
  contractNumber_plural: 'Contract numbers',
  unlinkedAlert:
    'EASi cannot display any additional information or related requests because this IT Governance request is not currently linked to a system, service, or contract. If this is an error, please use the button below to link the request.',
  newSystemAlert:
    'This request is for a completely new system, service, or contract and may not have other requests related to it. If this is an error, please use the button below to link the request to a system, service, or contract.',
  noSystemLinkedAlert:
    'The requester has indicated that this project does not support or use any existing CMS systems. If this is an error, use the button above to link systems to this request.',
  noExistingCMSSystem:
    'The requester has not indicated if this project supports or uses any existing CMS systems. If this is an error, use the button above to link systems to this request.',
  linkSystem: 'Link this request to a system, service, or contract',
  noContractNumber: 'No contract number listed',
  relatedRequests: 'Related requests',
  tableColumns: {
    projectTitle: 'Project title',
    process: 'Process',
    contractNumber: 'Contract number',
    status: 'Status',
    submissionDate: 'Submission date'
  },
  relatedRequestsTable: {
    id: 'related-requests-table',
    title: 'Related requests',
    empty: 'There are no additional requests linked to this system'
  }
};

export default admin;
