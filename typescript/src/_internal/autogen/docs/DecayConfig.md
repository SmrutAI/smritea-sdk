
# DecayConfig


## Properties

Name | Type
------------ | -------------
`_function` | string
`ratePerDay` | number
`scaleDays` | number
`zeroAfterDays` | number

## Example

```typescript
import type { DecayConfig } from ''

// TODO: Update the object below with actual values
const example = {
  "_function": null,
  "ratePerDay": null,
  "scaleDays": null,
  "zeroAfterDays": null,
} satisfies DecayConfig

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as DecayConfig
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


