
# MemoryResponse


## Properties

Name | Type
------------ | -------------
`activeFrom` | string
`activeTo` | string
`appId` | string
`content` | string
`createdAt` | string
`id` | string
`metadata` | object
`relativeStanding` | [RelativeStandingConfig](RelativeStandingConfig.md)
`scope` | [MemoryResponseScope](MemoryResponseScope.md)
`updatedAt` | string

## Example

```typescript
import type { MemoryResponse } from ''

// TODO: Update the object below with actual values
const example = {
  "activeFrom": 2026-06-01T00:00:00Z,
  "activeTo": 2026-06-01T00:00:00Z,
  "appId": null,
  "content": null,
  "createdAt": 2026-06-01T10:20:30.123Z,
  "id": null,
  "metadata": null,
  "relativeStanding": null,
  "scope": null,
  "updatedAt": 2026-06-03T14:45:07.456Z,
} satisfies MemoryResponse

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MemoryResponse
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


