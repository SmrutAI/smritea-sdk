
# MemoryMessageInput


## Properties

Name | Type
------------ | -------------
`actorId` | string
`actorName` | string
`actorType` | string
`content` | string
`eventOccurredAt` | string

## Example

```typescript
import type { MemoryMessageInput } from ''

// TODO: Update the object below with actual values
const example = {
  "actorId": null,
  "actorName": null,
  "actorType": null,
  "content": null,
  "eventOccurredAt": 2026-05-20T18:05:00Z,
} satisfies MemoryMessageInput

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MemoryMessageInput
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


