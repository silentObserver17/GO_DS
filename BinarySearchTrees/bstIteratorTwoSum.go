package binarysearchtrees

type bstIterator struct {
	stack []*TreeNode
	reverse bool
}

func pushAll(root *TreeNode, stack *[]*TreeNode, reverse bool) {
	for root != nil {
		*stack = append(*stack, root)

		if reverse {
			root = root.Right
		}else{
			root = root.Left
		}
	}
}

func newbstConstructor(root *TreeNode, reverse bool) bstIterator {
	it := bstIterator{
		stack: []*TreeNode{},
		reverse: reverse,
	}

	pushAll(root, &it.stack, reverse)
	return it
}

func (this *bstIterator) next() int{
	n := len(this.stack)
	node := this.stack[n - 1]
	this.stack = this.stack[:n-1]

	if this.reverse {
		pushAll(node.Left, &this.stack, this.reverse)
	}else{
		pushAll(node.Right, &this.stack, this.reverse)
	}

	return node.Val
}

func (this *bstIterator) hasNext() bool {
	return len(this.stack) > 0
}

func twoSumOptimal(root *TreeNode, k int) bool {
	if root == nil {
		return false
	}

	inc := newbstConstructor(root, false)
	desc := newbstConstructor(root, true)

	if !inc.hasNext() || !desc.hasNext() {
		return false
	}
	
	i := inc.next()
	j := desc.next()

	for i < j {
		if i + j == k {
			return true
		} else if i + j < k {
			if inc.hasNext(){
				i = inc.next()
			}else{
				break
			}
		}else{
			if desc.hasNext() {
				j = desc.next()				
			}else{
				break
			}
		}
	}

	return false
}