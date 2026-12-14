
# DocumentCreateRequest


## Properties

Name | Type
------------ | -------------
`content` | string
`entityExtractionOverrides` | [EntityExtractionOverrides](EntityExtractionOverrides.md)
`factExtractionOverrides` | [FactExtractionOverrides](FactExtractionOverrides.md)
`metadata` | object
`personaExtractionOverrides` | [PersonaExtractionConfig](PersonaExtractionConfig.md)
`relativeStanding` | [RelativeStandingConfig](RelativeStandingConfig.md)
`scope` | [DocumentCreateScope](DocumentCreateScope.md)

## Example

```typescript
import type { DocumentCreateRequest } from ''

// TODO: Update the object below with actual values
const example = {
  "content": null,
  "entityExtractionOverrides": null,
  "factExtractionOverrides": null,
  "metadata": null,
  "personaExtractionOverrides": null,
  "relativeStanding": null,
  "scope": null,
} satisfies DocumentCreateRequest

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as DocumentCreateRequest
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


