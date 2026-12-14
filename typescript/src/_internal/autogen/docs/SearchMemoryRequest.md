
# SearchMemoryRequest


## Properties

Name | Type
------------ | -------------
`fromTime` | string
`graphDepth` | number
`limit` | number
`metadataFilter` | object
`method` | [SearchMethod](SearchMethod.md)
`query` | string
`rerankerType` | [RerankerType](RerankerType.md)
`scope` | [MemoryFilterScope](MemoryFilterScope.md)
`speakerActorId` | string
`toTime` | string
`validAt` | string

## Example

```typescript
import type { SearchMemoryRequest } from ''

// TODO: Update the object below with actual values
const example = {
  "fromTime": 2026-01-01T00:00:00Z,
  "graphDepth": null,
  "limit": null,
  "metadataFilter": null,
  "method": null,
  "query": null,
  "rerankerType": null,
  "scope": null,
  "speakerActorId": null,
  "toTime": 2026-06-30T23:59:59Z,
  "validAt": 2026-06-01T09:30:00Z,
} satisfies SearchMemoryRequest

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as SearchMemoryRequest
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


