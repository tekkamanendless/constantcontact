package constantcontact

import (
	"context"
	"fmt"
	"net/http"
	"reflect"

	"github.com/tekkamanendless/restapiclient"
)

// HandlePagination handles pagination for a given output.
//
// "output" must be a pointer to a struct that embeds HasLinks, and there must be at least one
// slice field specified with `constantcontact:"paginated"`.
//
// This next pages will be fetched until there are no more pages.
// The subsequent slices specified as paginated will be appended to the original slice in "output".
func HandlePagination(ctx context.Context, restClient restapiclient.Client, output any) error {
	outputValue := reflect.ValueOf(output)
	if outputValue.Kind() != reflect.Pointer {
		return fmt.Errorf("output is not a pointer: %T", output)
	}
	for outputValue.Kind() == reflect.Pointer {
		outputValue = outputValue.Elem()
	}
	outputType := outputValue.Type()

	var paginatedStructFields []reflect.StructField
	for _, structField := range reflect.VisibleFields(outputType) {
		if structField.Tag.Get("constantcontact") == "paginated" {
			paginatedField := outputValue.FieldByName(structField.Name)
			if paginatedField.Kind() != reflect.Slice {
				return fmt.Errorf("paginated field is not a slice: %T", paginatedField)
			}
			paginatedStructFields = append(paginatedStructFields, structField)
		}
	}
	if len(paginatedStructFields) == 0 {
		return fmt.Errorf("no paginated fields found; expected at least one specified with `constantcontact:\"paginated\"`")
	}

	linker, ok := output.(Linker)
	if !ok {
		return fmt.Errorf("output is not a Linker")
	}

	nextLink := linker.GetLink("next")
	if nextLink == nil {
		// There was no original "next" page, so we're done.
		return nil
	}

	// Remove the original "next" link so that it's not present upon inspection later.
	linker.RemoveLink("next")

	pageNumber := 1 // We've already fetched the first page just by getting here.
	for nextLink != nil && nextLink.Href != "" {
		pageNumber++

		pageOutputPointerValue := reflect.New(outputType)
		err := restClient.Do(ctx, http.MethodGet, nextLink.Href, nil, pageOutputPointerValue.Interface())
		if err != nil {
			return fmt.Errorf("failed to get page %d: %w", pageNumber, err)
		}

		for _, structField := range paginatedStructFields {
			pageValue := pageOutputPointerValue.Elem().FieldByName(structField.Name)
			originalValue := outputValue.FieldByName(structField.Name)

			originalValue.Set(reflect.AppendSlice(originalValue, pageValue))
		}

		pageLinker, ok := reflect.TypeAssert[Linker](pageOutputPointerValue)
		if !ok {
			// This should be impossible.
			return fmt.Errorf("page output is not a Linker")
		}
		nextLink = pageLinker.GetLink("next")
	}

	return nil
}
