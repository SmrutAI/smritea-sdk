
# IngestionJobResult


## Properties

Name | Type
------------ | -------------
`explicitSkip` | boolean
`factsExtracted` | number
`memoryIds` | Array&lt;string&gt;
`skippedCount` | number
`updatedCount` | number

## Example

```typescript
import type { IngestionJobResult } from ''

// TODO: Update the object below with actual values
const example = {
  "explicitSkip": null,
  "factsExtracted": null,
  "memoryIds": null,
  "skippedCount": null,
  "updatedCount": null,
} satisfies IngestionJobResult

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as IngestionJobResult
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


