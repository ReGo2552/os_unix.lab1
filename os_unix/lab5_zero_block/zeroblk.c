#include <linux/blk-mq.h>
#include <linux/blkdev.h>
#include <linux/highmem.h>
#include <linux/init.h>
#include <linux/kernel.h>
#include <linux/module.h>
#include <linux/string.h>
#include <linux/version.h>

#define DEV_NAME    "zeroblk"
#define DEV_SIZE_MB 16
#define DEV_SECTORS ((sector_t)DEV_SIZE_MB * 1024 * 1024 / SECTOR_SIZE)

static int zeroblk_major;
static struct blk_mq_tag_set zeroblk_tag_set;
static struct gendisk *zeroblk_disk;

static blk_status_t zeroblk_queue_rq(struct blk_mq_hw_ctx *hctx,
				     const struct blk_mq_queue_data *bd)
{
	struct request *req = bd->rq;
	struct req_iterator iter;
	struct bio_vec bvec;

	blk_mq_start_request(req);

	if (req_op(req) != REQ_OP_READ) {
		blk_mq_end_request(req, BLK_STS_NOTSUPP);
		return BLK_STS_OK;
	}

	rq_for_each_segment(bvec, req, iter) {
		void *page = kmap_local_page(bvec.bv_page);

		memset(page + bvec.bv_offset, 0, bvec.bv_len);
		kunmap_local(page);
		flush_dcache_page(bvec.bv_page);
	}

	blk_mq_end_request(req, BLK_STS_OK);
	return BLK_STS_OK;
}

static const struct blk_mq_ops zeroblk_mq_ops = {
	.queue_rq = zeroblk_queue_rq,
};

static const struct block_device_operations zeroblk_fops = {
	.owner = THIS_MODULE,
};

static int __init zeroblk_init(void)
{
	int err;

	zeroblk_major = register_blkdev(0, DEV_NAME);
	if (zeroblk_major < 0)
		return zeroblk_major;

	zeroblk_tag_set.ops = &zeroblk_mq_ops;
	zeroblk_tag_set.nr_hw_queues = 1;
	zeroblk_tag_set.queue_depth = 64;
	zeroblk_tag_set.numa_node = NUMA_NO_NODE;

	err = blk_mq_alloc_tag_set(&zeroblk_tag_set);
	if (err)
		goto err_unregister;

#if LINUX_VERSION_CODE >= KERNEL_VERSION(6, 9, 0)
	{
		struct queue_limits lim = {
			.logical_block_size = SECTOR_SIZE,
		};
		zeroblk_disk = blk_mq_alloc_disk(&zeroblk_tag_set, &lim, NULL);
	}
#else
	zeroblk_disk = blk_mq_alloc_disk(&zeroblk_tag_set, NULL);
#endif
	if (IS_ERR(zeroblk_disk)) {
		err = PTR_ERR(zeroblk_disk);
		goto err_free_tag_set;
	}

#if LINUX_VERSION_CODE < KERNEL_VERSION(6, 9, 0)
	blk_queue_logical_block_size(zeroblk_disk->queue, SECTOR_SIZE);
#endif

	zeroblk_disk->major = zeroblk_major;
	zeroblk_disk->first_minor = 0;
	zeroblk_disk->minors = 1;
	zeroblk_disk->flags |= GENHD_FL_NO_PART;
	zeroblk_disk->fops = &zeroblk_fops;
	strscpy(zeroblk_disk->disk_name, DEV_NAME, sizeof(zeroblk_disk->disk_name));
	set_capacity(zeroblk_disk, DEV_SECTORS);
	set_disk_ro(zeroblk_disk, 1);

	err = add_disk(zeroblk_disk);
	if (err)
		goto err_put_disk;

	pr_info("zeroblk: registered /dev/%s (major %d, %d MiB, read-only)\n",
		DEV_NAME, zeroblk_major, DEV_SIZE_MB);
	return 0;

err_put_disk:
	put_disk(zeroblk_disk);
err_free_tag_set:
	blk_mq_free_tag_set(&zeroblk_tag_set);
err_unregister:
	unregister_blkdev(zeroblk_major, DEV_NAME);
	return err;
}

static void __exit zeroblk_exit(void)
{
	del_gendisk(zeroblk_disk);
	put_disk(zeroblk_disk);
	blk_mq_free_tag_set(&zeroblk_tag_set);
	unregister_blkdev(zeroblk_major, DEV_NAME);
	pr_info("zeroblk: unregistered /dev/%s\n", DEV_NAME);
}

module_init(zeroblk_init);
module_exit(zeroblk_exit);

MODULE_LICENSE("GPL");
MODULE_DESCRIPTION("Read-only block device imitating /dev/zero");
