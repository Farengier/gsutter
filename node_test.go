package gsutter_test

import (
	"fmt"
	"time"

	"github.com/Farengier/gsutter"
)

func ExampleManage_tree() {
	const (
		dl1_1 = gsutter.Name("L1-1")
		dl1_2 = gsutter.Name("L1-2")
		dl2_1 = gsutter.Name("L2-1")
	)
	m := gsutter.Manage()
	m.Add(
		dl1_1,
		[]gsutter.Name{gsutter.ROOT},
		gsutter.CloseKiller(func() error {
			time.Sleep(time.Millisecond * 10)
			fmt.Println("L1-1")
			return nil
		}, func() {}),
	)
	m.Add(
		dl1_2,
		[]gsutter.Name{gsutter.ROOT},
		gsutter.CloseKiller(func() error {
			time.Sleep(time.Millisecond * 20)
			fmt.Println("L1-2")
			return nil
		}, func() {}),
	)
	m.Add(
		dl2_1,
		[]gsutter.Name{dl1_1, dl1_2},
		gsutter.CloseKiller(func() error {
			time.Sleep(time.Millisecond * 10)
			fmt.Println("L2-1")
			return nil
		}, func() {}),
	)
	go func() {
		time.Sleep(time.Millisecond * 10)
		m.Stop()
	}()
	m.WaitForGracefulShutdown()

	//Output:
	// L2-1
	// L1-1
	// L1-2
}
