
# PublicIngestionJobView


## Properties

Name | Type
------------ | -------------
`document` | [DocumentView](DocumentView.md)
`documentId` | string
`error` | string
`jobId` | string
`result` | [CreateMemoryResponse](CreateMemoryResponse.md)
`retryable` | boolean
`status` | [IngestionJobStatus](IngestionJobStatus.md)

## Example

```typescript
import type { PublicIngestionJobView } from ''

// TODO: Update the object below with actual values
const example = {
  "document": null,
  "documentId": null,
  "error": null,
  "jobId": null,
  "result": null,
  "retryable": null,
  "status": null,
} satisfies PublicIngestionJobView

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PublicIngestionJobView
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


