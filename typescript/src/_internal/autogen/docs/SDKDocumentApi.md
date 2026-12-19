# SDKDocumentApi

All URIs are relative to *http://api.smritea.ai/api/v1*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**sdkCreateDocument**](SDKDocumentApi.md#sdkcreatedocument) | **POST** /api/v1/sdk/documents | Create a document |



## sdkCreateDocument

> DocumentCreateResponse sdkCreateDocument(xAppID, request)

Create a document

Save a document and create its memories with quota and rate limit enforcement

### Example

```ts
import {
  Configuration,
  SDKDocumentApi,
} from '';
import type { SdkCreateDocumentRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const config = new Configuration({ 
    // To configure API key authorization: ApiKeyAuth
    apiKey: "YOUR API KEY",
  });
  const api = new SDKDocumentApi(config);

  const body = {
    // string | App ID
    xAppID: xAppID_example,
    // DocumentCreateRequest | Document creation details
    request: ...,
  } satisfies SdkCreateDocumentRequest;

  try {
    const data = await api.sdkCreateDocument(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **xAppID** | `string` | App ID | [Defaults to `undefined`] |
| **request** | [DocumentCreateRequest](DocumentCreateRequest.md) | Document creation details | |

### Return type

[**DocumentCreateResponse**](DocumentCreateResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Document created successfully |  -  |
| **207** | Partial success - some content could not be processed; created memories returned |  -  |
| **400** | Invalid request |  -  |
| **401** | Unauthorized - invalid or missing API key |  -  |
| **402** | Quota exhausted - payment required |  -  |
| **429** | Rate limit exceeded - please retry later |  -  |
| **500** | Internal server error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

