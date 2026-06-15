package main

import (
	"errors"
	"fmt"
	"log"

	"buf.build/go/protovalidate"
	examplev1 "github.com/haines/protovalidate-violation-field-descriptor/gen/example/v1"
)

func main() {
	err := protovalidate.Validate(&examplev1.Example{
		Value: examplev1.Value_VALUE_UNSPECIFIED,
		Values: map[string]examplev1.Value{"foo": examplev1.Value_VALUE_UNSPECIFIED},
	})
	validationErr, ok := errors.AsType[*protovalidate.ValidationError](err)
	if !ok {
		log.Fatalln(err)
	}

	for _, violation := range validationErr.Violations {
		fmt.Println(violation)
		fmt.Println(violation.FieldDescriptor)
		fmt.Println()
	}
}
